package caelum

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

func decodeObject(data []byte, name string) (map[string]json.RawMessage, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}

	if fields == nil {
		return nil, fmt.Errorf("%s must be an object", name)
	}

	return fields, nil
}

func decodeField[T any](fields map[string]json.RawMessage, name string, value *T) error {
	return decodeFieldFunc(fields, name, func(raw []byte) error { return json.Unmarshal(raw, value) })
}

func decodeOptionalField[T any](fields map[string]json.RawMessage, name string, value *T) error {
	if bytes.Equal(bytes.TrimSpace(fields[name]), []byte("null")) {
		return nil
	}

	return decodeField(fields, name, value)
}

func decodeFieldFunc(fields map[string]json.RawMessage, name string, decode func(raw []byte) error) error {
	raw, ok := fields[name]
	if !ok {
		return nil
	}

	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return fmt.Errorf("field %q cannot be null", name)
	}

	if err := decode(raw); err != nil {
		return fmt.Errorf("field %q: %w", name, err)
	}

	return nil
}

func decodeVariant(data []byte, kind string, decode func(name string, raw []byte) error) error {
	variants, err := decodeObject(data, kind)
	if err != nil {
		return err
	}

	if len(variants) != 1 {
		return fmt.Errorf("%s must have exactly one variant", kind)
	}

	for name, raw := range variants {
		if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			return fmt.Errorf("%s variant %q cannot be null", kind, name)
		}

		if err := decode(name, raw); err != nil {
			return err
		}
	}

	return nil
}

func decodeString(data []byte) (string, error) {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return "", errors.New("expected string")
	}

	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return "", err
	}

	return value, nil
}
