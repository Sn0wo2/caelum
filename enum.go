package caelum

import (
	"encoding/json"
	"fmt"
	"slices"
)

var (
	colorDepths     = []ColorDepth{ColorDepthTrueColor, ColorDepthANSI256, ColorDepthANSI16, ColorDepthNoColor}
	levelAlignments = []LevelAlignment{LevelAlignmentLeft, LevelAlignmentRight}
	rotations       = []Rotation{RotationNone, RotationRename, RotationCompress}
	formats         = []Format{FormatCompact, FormatPretty, FormatJSON}
	writerTargets   = []WriterTarget{
		WriterTargetStdout,
		WriterTargetStderr,
		WriterTargetBuffered,
		WriterTargetFile,
		WriterTargetAsyncStdout,
		WriterTargetAsyncStderr,
	}
)

func encodeEnum[T ~string](value T, name string, values []T) ([]byte, error) {
	if !slices.Contains(values, value) {
		return nil, fmt.Errorf("invalid %s %q", name, value)
	}

	return json.Marshal(string(value))
}

func decodeEnum[T ~string](data []byte, dest *T, name string, values []T) error {
	value, err := decodeString(data)
	if err != nil {
		return err
	}

	if !slices.Contains(values, T(value)) {
		return fmt.Errorf("invalid %s %q", name, value)
	}

	*dest = T(value)

	return nil
}

func (depth ColorDepth) MarshalJSON() ([]byte, error) {
	return encodeEnum(depth, "color depth", colorDepths)
}

func (depth *ColorDepth) UnmarshalJSON(data []byte) error {
	return decodeEnum(data, depth, "color depth", colorDepths)
}

func (alignment LevelAlignment) MarshalJSON() ([]byte, error) {
	return encodeEnum(alignment, "level alignment", levelAlignments)
}

func (alignment *LevelAlignment) UnmarshalJSON(data []byte) error {
	return decodeEnum(data, alignment, "level alignment", levelAlignments)
}

func (rotation Rotation) MarshalJSON() ([]byte, error) {
	if rotation == "" {
		rotation = RotationNone
	}

	return encodeEnum(rotation, "rotation", rotations)
}

func (rotation *Rotation) UnmarshalJSON(data []byte) error {
	return decodeEnum(data, rotation, "rotation", rotations)
}

func (format Format) MarshalJSON() ([]byte, error) {
	return encodeEnum(format, "format", formats)
}

func (format *Format) UnmarshalJSON(data []byte) error {
	return decodeEnum(data, format, "format", formats)
}

func (target WriterTarget) MarshalJSON() ([]byte, error) {
	return encodeEnum(target, "writer target", writerTargets)
}

func (target *WriterTarget) UnmarshalJSON(data []byte) error {
	return decodeEnum(data, target, "writer target", writerTargets)
}

func (mode AsyncMode) MarshalJSON() ([]byte, error) {
	return encodeEnum(mode, "async mode", []AsyncMode{AsyncModeNative})
}

func (mode *AsyncMode) UnmarshalJSON(data []byte) error {
	return decodeEnum(data, mode, "async mode", []AsyncMode{AsyncModeNative})
}
