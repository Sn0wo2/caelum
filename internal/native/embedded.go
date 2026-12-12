//go:build (windows || linux || darwin) && (amd64 || arm64)

package native

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"

	prebuilt "github.com/Sn0wo2/caelum-native"
)

func loadEmbedded() (*API, error) {
	path, err := cacheLibrary()
	if err != nil {
		return nil, fmt.Errorf("caelum: load embedded acta library: %w", err)
	}

	lookup, err := open(path)
	if err != nil {
		return nil, fmt.Errorf("caelum: open embedded acta library: %w", err)
	}

	return bind(lookup)
}

func cacheLibrary() (path string, err error) {
	cacheBase, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("get user cache directory: %w", err)
	}

	if cacheBase, err = filepath.Abs(cacheBase); err != nil {
		return "", fmt.Errorf("resolve user cache directory: %w", err)
	}

	if err = validateCachePath(cacheBase, cacheBase, true); err != nil {
		return "", fmt.Errorf("refuse insecure cache ancestor: %w", err)
	}

	cacheRoot := filepath.Join(cacheBase, "caelum", "libraries")
	if err = os.MkdirAll(cacheRoot, 0o700); err != nil {
		return "", fmt.Errorf("create private cache directory %s: %w", cacheRoot, err)
	}

	if err = validateCachePath(cacheRoot, cacheBase, false); err != nil {
		return "", fmt.Errorf("refuse insecure cache directory %s: %w", cacheRoot, err)
	}

	hash := sha256.Sum256(prebuilt.Library)
	identity := sha256.Sum256(append([]byte(prebuilt.Name+"\x00"), hash[:]...))
	path = filepath.Join(cacheRoot, hex.EncodeToString(identity[:]), prebuilt.Name)

	switch cached, err := verifyCachedFile(path, cacheBase, hash); {
	case err != nil:
		return "", err
	case cached:
		return path, nil
	}

	tempDir, err := os.MkdirTemp(cacheRoot, ".install-")
	if err != nil {
		return "", fmt.Errorf("stage file in private cache %s: %w", cacheRoot, err)
	}

	defer func() {
		if removeErr := os.RemoveAll(tempDir); removeErr != nil {
			err = errors.Join(err, fmt.Errorf("remove private cache staging directory: %w", removeErr))
		}
	}()

	if err = validateCachePath(tempDir, cacheBase, false); err != nil {
		return "", fmt.Errorf("refuse insecure cache staging directory: %w", err)
	}

	root, err := os.OpenRoot(tempDir)
	if err != nil {
		return "", fmt.Errorf("open private cache staging directory: %w", err)
	}

	file, err := root.OpenFile(prebuilt.Name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", errors.Join(fmt.Errorf("create staged cache file: %w", err), root.Close())
	}

	err = file.Chmod(0o600)
	if err == nil {
		_, err = file.Write(prebuilt.Library)
	}

	if err == nil {
		err = file.Sync()
	}

	if err = errors.Join(err, file.Close(), root.Close()); err != nil {
		return "", fmt.Errorf("write staged cache file: %w", err)
	}

	if err = verifyPrivateFile(filepath.Join(tempDir, prebuilt.Name), hash); err != nil {
		return "", fmt.Errorf("staged cache file failed size or SHA-256 verification: %w", err)
	}

	if err = os.Rename(tempDir, filepath.Dir(path)); err != nil {
		cached, cacheErr := verifyCachedFile(path, cacheBase, hash)
		if cached {
			return path, nil
		}

		return "", errors.Join(fmt.Errorf("atomically install cached file: %w", err), cacheErr)
	}

	return path, nil
}

func validateCachePath(directory, cacheBase string, allowMissing bool) error {
	for current := directory; runtime.GOOS != "windows" || current != cacheBase; current = filepath.Dir(current) {
		info, err := os.Lstat(current)
		switch {
		case allowMissing && errors.Is(err, fs.ErrNotExist):
		case err != nil:
			return err
		case !info.IsDir():
			return fmt.Errorf("%s is not a real directory", current)
		case runtime.GOOS != "windows":
			mode := info.Mode().Perm()

			relative, _ := filepath.Rel(cacheBase, current)
			if relative != "." && filepath.IsLocal(relative) && mode&0o077 != 0 {
				return fmt.Errorf("%s has non-private permissions %04o", current, mode)
			}

			if mode&0o022 != 0 {
				return fmt.Errorf("%s is writable by group or others", current)
			}
		}

		if filepath.Dir(current) == current {
			return nil
		}
	}

	return nil
}

func verifyCachedFile(path, cacheBase string, hash [sha256.Size]byte) (bool, error) {
	dir := filepath.Dir(path)
	if _, err := os.Lstat(dir); errors.Is(err, fs.ErrNotExist) {
		return false, nil
	} else if err != nil {
		return false, fmt.Errorf("inspect cache directory: %w", err)
	}

	if err := validateCachePath(dir, cacheBase, false); err != nil {
		return false, fmt.Errorf("refuse insecure cache directory: %w", err)
	}

	if err := verifyPrivateFile(path, hash); err != nil {
		return false, fmt.Errorf("refuse invalid cached file %s: %w", path, err)
	}

	return true, nil
}

func verifyPrivateFile(path string, hash [sha256.Size]byte) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}

	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file", path)
	}

	if mode := info.Mode().Perm(); runtime.GOOS != "windows" && mode&0o077 != 0 {
		return fmt.Errorf("%s has non-private permissions %04o", path, mode)
	}

	if info.Size() != int64(len(prebuilt.Library)) {
		return fmt.Errorf("%s has unexpected size %d (want %d)", path, info.Size(), len(prebuilt.Library))
	}

	file, err := os.OpenInRoot(filepath.Dir(path), filepath.Base(path))
	if err != nil {
		return err
	}

	digest := sha256.New()

	_, err = io.Copy(digest, file)
	if err = errors.Join(err, file.Close()); err != nil {
		return err
	}

	if !bytes.Equal(digest.Sum(nil), hash[:]) {
		return fmt.Errorf("%s failed size or SHA-256 verification", path)
	}

	return nil
}
