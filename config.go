package caelum

import (
	"encoding/json"
	"io"
)

type Loader interface {
	Lookup(name string) (uintptr, error)
}

type Config struct {
	Loader         Loader
	Writer         io.Writer
	Capacity       int
	NativeConfig   json.RawMessage
	Filter         string
	Writers        []Writer
	DisableCaller  bool
	CallerSkip     int
	Stacktrace     []Level
	filterExplicit bool
}

func DefaultConfig() Config {
	return Config{Filter: "info", Writers: []Writer{DefaultWriter()}}
}

func (config Config) MarshalJSON() ([]byte, error) {
	filter := config.Filter
	if filter == "" && !config.filterExplicit {
		filter = "info"
	}

	writers := config.Writers
	if writers == nil {
		writers = []Writer{DefaultWriter()}
	}

	return json.Marshal(struct {
		Filter  string   `json:"filter"`
		Writers []Writer `json:"writers"`
	}{Filter: filter, Writers: writers})
}

func (config *Config) UnmarshalJSON(data []byte) error {
	fields, err := decodeObject(data, "config")
	if err != nil {
		return err
	}

	value := DefaultConfig()
	if err := decodeField(fields, "filter", &value.Filter); err != nil {
		return err
	}

	_, value.filterExplicit = fields["filter"]

	if err := decodeField(fields, "writers", &value.Writers); err != nil {
		return err
	}

	*config = value

	return nil
}
