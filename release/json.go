package release

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"strings"
)

func decodeStrict(raw []byte, dst any) error {
	return decodeChecked(raw, dst, nil)
}

func decodeChecked(raw []byte, dst any, allowUnknown func(reflect.Type) bool) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return fmt.Errorf("%w: expected JSON object", ErrInvalidJSON)
	}
	targetType := reflect.TypeOf(dst)
	if targetType != nil && targetType.Kind() == reflect.Pointer {
		targetType = targetType.Elem()
	}
	if err := scanJSON(trimmed, targetType, allowUnknown); err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	if allowUnknown == nil {
		dec.DisallowUnknownFields()
	}
	if err := dec.Decode(dst); err != nil {
		if strings.Contains(err.Error(), "json: unknown field ") {
			return fmt.Errorf("%w: %w", ErrUnknownField, err)
		}
		return fmt.Errorf("%w: %w", ErrInvalidJSON, err)
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return fmt.Errorf("%w: trailing data after JSON object", ErrInvalidJSON)
	}
	return nil
}

func scanJSON(trimmed []byte, rootType reflect.Type, allowUnknown func(reflect.Type) bool) error {
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	if err := scanValue(dec, rootType, allowUnknown); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		if err == nil {
			return fmt.Errorf("%w: trailing data after JSON object", ErrInvalidJSON)
		}
		return fmt.Errorf("%w: %w", ErrInvalidJSON, err)
	}
	return nil
}

func scanValue(dec *json.Decoder, typ reflect.Type, allowUnknown func(reflect.Type) bool) error {
	for typ != nil && typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	tok, err := dec.Token()
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidJSON, err)
	}
	delim, ok := tok.(json.Delim)
	if !ok {
		return nil
	}
	switch delim {
	case '{':
		return scanObject(dec, typ, allowUnknown)
	case '[':
		var elemType reflect.Type
		if typ != nil && (typ.Kind() == reflect.Slice || typ.Kind() == reflect.Array) {
			elemType = typ.Elem()
		}
		for dec.More() {
			if err := scanValue(dec, elemType, allowUnknown); err != nil {
				return err
			}
		}
		if _, err := dec.Token(); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidJSON, err)
		}
		return nil
	default:
		return fmt.Errorf("%w: unexpected delimiter %q", ErrInvalidJSON, delim)
	}
}

func scanObject(dec *json.Decoder, typ reflect.Type, allowUnknown func(reflect.Type) bool) error {
	var fields map[string]reflect.Type
	var mapElem reflect.Type
	canIgnoreUnknown := typ == nil
	if typ != nil {
		switch typ.Kind() {
		case reflect.Struct:
			fields = structJSONFields(typ)
			canIgnoreUnknown = allowUnknown != nil && allowUnknown(typ)
		case reflect.Map:
			mapElem = typ.Elem()
			canIgnoreUnknown = true
		}
	}

	seen := make(map[string]struct{})
	for dec.More() {
		kTok, err := dec.Token()
		if err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidJSON, err)
		}
		key, ok := kTok.(string)
		if !ok {
			return fmt.Errorf("%w: object key must be a string", ErrInvalidJSON)
		}
		if _, dup := seen[key]; dup {
			return fmt.Errorf("%w: %w: %q", ErrInvalidJSON, ErrDuplicateKey, key)
		}
		seen[key] = struct{}{}

		var valType reflect.Type
		switch {
		case fields != nil:
			if ft, exact := fields[key]; exact {
				valType = ft
			} else {
				for canonical := range fields {
					if strings.EqualFold(key, canonical) {
						return fmt.Errorf("%w: key %q does not match canonical %q", ErrUnknownField, key, canonical)
					}
				}
				if !canIgnoreUnknown {
					return fmt.Errorf("%w: unknown field %q", ErrUnknownField, key)
				}
			}
		case mapElem != nil:
			valType = mapElem
		}

		if err := scanValue(dec, valType, allowUnknown); err != nil {
			return err
		}
	}
	if _, err := dec.Token(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidJSON, err)
	}
	return nil
}

func structJSONFields(typ reflect.Type) map[string]reflect.Type {
	out := make(map[string]reflect.Type, typ.NumField())
	for i := range typ.NumField() {
		f := typ.Field(i)
		if !f.IsExported() {
			continue
		}
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "" || name == "-" {
			continue
		}
		out[name] = f.Type
	}
	return out
}
