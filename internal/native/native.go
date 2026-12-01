package native

import (
	"fmt"
	"sync"

	"github.com/ebitengine/purego"
)

const ABIVersion = 2

type API struct {
	ActaVersion func() string
	LastError   func() string
	Create      func(config []byte, configLen, capacity uintptr, handle *uint64) int32
	Log         func(handle uint64, level uint32, message *byte, messageLen uintptr) int32
	Event       func(handle uint64, event []byte, eventLen uintptr) int32
	CreateSpan  func(handle uint64, event []byte, eventLen uintptr, id *uint32) int32
	RecordSpan  func(handle uint64, id uint32, fields []byte, fieldsLen uintptr) int32
	CloseSpan   func(handle uint64, id uint32) int32
	Drain       func(handle uint64, output []byte, capacity uintptr, written *uintptr, dropped *uint64) int32
	SetFilter   func(handle uint64, filter *byte, filterLen uintptr) int32
	Destroy     func(handle uint64) int32
}

type loader interface {
	Lookup(name string) (uintptr, error)
}

var embedded = sync.OnceValues(loadEmbedded)

func Load(library loader) (*API, error) {
	if library == nil {
		return embedded()
	}

	return bind(library.Lookup)
}

func bind(lookup func(name string) (uintptr, error)) (*API, error) {
	api := &API{}

	var abiVersion func() uint32

	for _, binding := range []struct {
		name string
		fn   any
	}{
		{"acta_abi_version", &abiVersion},
		{"acta_version", &api.ActaVersion},
		{"acta_last_error", &api.LastError},
		{"acta_logger_create", &api.Create},
		{"acta_logger_log", &api.Log},
		{"acta_logger_event", &api.Event},
		{"acta_logger_create_span", &api.CreateSpan},
		{"acta_logger_record_span", &api.RecordSpan},
		{"acta_logger_close_span", &api.CloseSpan},
		{"acta_logger_drain", &api.Drain},
		{"acta_logger_set_filter", &api.SetFilter},
		{"acta_logger_destroy", &api.Destroy},
	} {
		address, err := lookup(binding.name)
		if err != nil {
			return nil, fmt.Errorf("caelum: resolve %s: %w", binding.name, err)
		}

		if address == 0 {
			return nil, fmt.Errorf("caelum: resolve %s: null address", binding.name)
		}

		purego.RegisterFunc(binding.fn, address)
	}

	if version := abiVersion(); version != ABIVersion {
		return nil, fmt.Errorf("caelum: unsupported acta ABI version %d (want %d)", version, ABIVersion)
	}

	return api, nil
}
