package caelum

import (
	"cmp"
	"runtime/debug"
	"strings"
)

const modulePath = "github.com/Sn0wo2/caelum"

func (l *Logger) CaelumVersion() string {
	var version string

	if info, ok := debug.ReadBuildInfo(); ok {
		if info.Main.Path == modulePath {
			version = info.Main.Version
		}

		for _, dependency := range info.Deps {
			if dependency.Path == modulePath {
				version = cmp.Or(dependency.Replace, dependency).Version

				break
			}
		}
	}

	if version == "" || version == "(devel)" {
		return "devel"
	}

	return strings.TrimPrefix(version, "v")
}

func (l *Logger) ActaVersion() string {
	return l.api.ActaVersion()
}
