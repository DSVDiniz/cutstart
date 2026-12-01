// Copyright (C) 2026  Davi Silva Valério Diniz <davi.diniz101@gmail.com>
//
// This program is free software; you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation; either version 2 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License along
// with this program; if not, see <https://www.gnu.org/licenses/>.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var colorType = reflect.TypeOf(rl.Color{})

func FormatHexColor(c rl.Color) string {
	if c.A == 255 {
		return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02X%02X%02X%02X", c.R, c.G, c.B, c.A)
}

func ParseHexColor(hexStr string) (rl.Color, error) {
	hexStr = strings.TrimSpace(hexStr)
	if !strings.HasPrefix(hexStr, "#") {
		return rl.Color{}, fmt.Errorf("color %q must start with #", hexStr)
	}
	hex := hexStr[1:]
	if len(hex) != 6 && len(hex) != 8 {
		return rl.Color{}, fmt.Errorf("color %q must be #RRGGBB or #RRGGBBAA", hexStr)
	}

	r, err := strconv.ParseUint(hex[0:2], 16, 8)
	if err != nil {
		return rl.Color{}, fmt.Errorf("invalid red component in %q: %w", hexStr, err)
	}
	g, err := strconv.ParseUint(hex[2:4], 16, 8)
	if err != nil {
		return rl.Color{}, fmt.Errorf("invalid green component in %q: %w", hexStr, err)
	}
	b, err := strconv.ParseUint(hex[4:6], 16, 8)
	if err != nil {
		return rl.Color{}, fmt.Errorf("invalid blue component in %q: %w", hexStr, err)
	}

	alpha := uint64(255)
	if len(hex) == 8 {
		alpha, err = strconv.ParseUint(hex[6:8], 16, 8)
		if err != nil {
			return rl.Color{}, fmt.Errorf("invalid alpha component in %q: %w", hexStr, err)
		}
	}

	return rl.Color{R: uint8(r), G: uint8(g), B: uint8(b), A: uint8(alpha)}, nil
}
func WriteThemeValue(sb *strings.Builder, prefix string, val reflect.Value) error {
	kind := val.Kind()
	vType := val.Type()
	if kind == reflect.Pointer {
		if val.IsNil() {
			return nil
		}
		val = val.Elem()
	}

	if vType == colorType {
		c := val.Interface().(rl.Color)
		fmt.Fprintf(sb, "%s = %s\n", prefix, FormatHexColor(c))
		return nil
	}

	switch kind {
	case reflect.Float32, reflect.Float64:
		formattedFloat := strconv.FormatFloat(val.Float(), 'f', -1, vType.Bits())
		fmt.Fprintf(sb, "%s = %s\n", prefix, formattedFloat)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		fmt.Fprintf(sb, "%s = %d\n", prefix, val.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		fmt.Fprintf(sb, "%s = %d\n", prefix, val.Uint())
	case reflect.Bool:
		fmt.Fprintf(sb, "%s = %t\n", prefix, val.Bool())
	case reflect.String:
		fmt.Fprintf(sb, "%s = %s\n", prefix, val.String())
	case reflect.Struct:
		for i := range vType.NumField() {
			field := vType.Field(i)
			if !field.IsExported() {
				continue
			}
			fv := val.Field(i)
			nextPrefix := prefix
			if !field.Anonymous {
				if nextPrefix == "" {
					nextPrefix = field.Name
				} else {
					nextPrefix = nextPrefix + "." + field.Name
				}
			}
			if err := WriteThemeValue(sb, nextPrefix, fv); err != nil {
				return err
			}
		}
		sb.WriteString("\n")
	case reflect.Map:
		mapKeyType := vType.Key().Kind()
		switch mapKeyType {
		case reflect.String:
			keys := make([]string, 0, val.Len())
			for _, k := range val.MapKeys() {
				keys = append(keys, k.String())
			}
			slices.Sort(keys)
			for _, k := range keys {
				kv := reflect.ValueOf(k).Convert(vType.Key())
				nextPrefix := k
				if prefix != "" {
					nextPrefix = prefix + "." + k
				}
				err := WriteThemeValue(sb, nextPrefix, val.MapIndex(kv))
				if err != nil {
					return err
				}
			}
		default:
			return fmt.Errorf("unsupported map key type %s for %s", vType.Key(), prefix)
		}
	default:
		return fmt.Errorf("unsupported field type %s for %s", vType, prefix)
	}
	return nil
}

func IsSectionType(t reflect.Type) bool {
	if t == colorType {
		return false
	}
	return t.Kind() == reflect.Struct || t.Kind() == reflect.Map
}

func BuildThemeContent(v reflect.Value) (string, error) {
	var sb strings.Builder
	sb.WriteString("# theme configuration\n")
	sb.WriteString("# Colors use #RRGGBB or #RRGGBBAA hex format\n\n")
	if err := WriteThemeValue(&sb, "", v); err != nil {
		return "", err
	}
	return sb.String(), nil
}

func WriteThemeFile(path string, t any) error {
	v := reflect.ValueOf(t)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return fmt.Errorf("theme must be a struct, got %T", t)
	}

	content, err := BuildThemeContent(v)
	if err != nil {
		return err
	}

	return os.WriteFile(path, []byte(content), 0644)
}

func HasFieldPath(t reflect.Type, path string) bool {
	if path == "" || t == colorType || t.Kind() != reflect.Struct {
		return path == ""
	}
	head, rest, hasDot := strings.Cut(path, ".")
	sf, ok := t.FieldByName(head)
	if !ok || !sf.IsExported() {
		return false
	}
	if !hasDot {
		return !IsSectionType(sf.Type)
	}
	return HasFieldPath(sf.Type, rest)
}

func SetThemeValue(v reflect.Value, path, val string) error {
	vType := v.Type()
	kind := v.Kind()
	if path == "" {
		if v.Type() == colorType {
			col, err := ParseHexColor(val)
			if err != nil {
				return err
			}
			v.Set(reflect.ValueOf(col))
			return nil
		}
		switch kind {
		case reflect.Float32, reflect.Float64:
			f, err := strconv.ParseFloat(val, vType.Bits())
			if err != nil {
				return fmt.Errorf("invalid float %q: %w", val, err)
			}
			v.SetFloat(f)
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			n, err := strconv.ParseInt(val, 10, vType.Bits())
			if err != nil {
				return fmt.Errorf("invalid int %q: %w", val, err)
			}
			v.SetInt(n)
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			n, err := strconv.ParseUint(val, 10, vType.Bits())
			if err != nil {
				return fmt.Errorf("invalid uint %q: %w", val, err)
			}
			v.SetUint(n)
		case reflect.Bool:
			b, err := strconv.ParseBool(val)
			if err != nil {
				return fmt.Errorf("invalid bool %q: %w", val, err)
			}
			v.SetBool(b)
		case reflect.String:
			v.SetString(val)
		default:
			return fmt.Errorf("unsupported type %s", vType)
		}
		return nil
	}

	if kind == reflect.Struct && vType != colorType {
		head, rest, hasDot := strings.Cut(path, ".")
		f := v.FieldByName(head)
		if !f.IsValid() || !f.CanSet() {
			return fmt.Errorf("unknown field %q", head)
		}
		if !hasDot {
			return SetThemeValue(f, "", val)
		}
		return SetThemeValue(f, rest, val)
	}

	if kind == reflect.Map {
		if vType.Key().Kind() != reflect.String {
			return fmt.Errorf("unsupported map key type %s", vType.Key())
		}
		if v.IsNil() {
			v.Set(reflect.MakeMap(vType))
		}

		elemType := vType.Elem()
		mapKey, rest := path, ""
		if elemType.Kind() == reflect.Struct && elemType != colorType {
			found := false
			for i := len(path) - 1; i >= 0; i-- {
				hasFieldPath := HasFieldPath(elemType, path[i+1:])
				if path[i] == '.' && hasFieldPath {
					mapKey = path[:i]
					rest = path[i+1:]
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("unknown field in %q", path)
			}
		}

		keyVal := reflect.ValueOf(mapKey).Convert(vType.Key())
		elem := reflect.New(elemType).Elem()
		existing := v.MapIndex(keyVal)
		if existing.IsValid() {
			elem.Set(existing)
		}
		err := SetThemeValue(elem, rest, val)
		if err != nil {
			return err
		}
		v.SetMapIndex(keyVal, elem)
		return nil
	}

	return fmt.Errorf("unknown key %q", path)
}

func GetProgramThemeVersion(v reflect.Value) (int64, bool) {
	f := v.FieldByName("Version")
	if !f.IsValid() {
		return 0, false
	}
	switch f.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return f.Int(), true
	default:
		return 0, false
	}
}

func MigrateThemeFile(path string, oldContent string, v reflect.Value, fileVersionStr string, programVersion int64) error {
	defaultContent, err := BuildThemeContent(v)
	if err != nil {
		return err
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "# Theme version mismatch (file version: %s, program version: %d).\n", fileVersionStr, programVersion)
	sb.WriteString("# Your previous theme configuration has been commented out below, and the default theme has been appended.\n\n")

	trimmed := strings.TrimRight(oldContent, "\r\n")
	if trimmed != "" {
		for _, line := range strings.Split(trimmed, "\n") {
			line = strings.TrimSuffix(line, "\r")
			if line == "" {
				sb.WriteString("#\n")
			} else {
				sb.WriteString("# ")
				sb.WriteString(line)
				sb.WriteString("\n")
			}
		}
		sb.WriteString("\n")
	}

	sb.WriteString(defaultContent)
	return os.WriteFile(path, []byte(sb.String()), 0644)
}

func LoadThemeFile(path string, t any) error {
	v := reflect.ValueOf(t)
	if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("theme must be a non-nil pointer to struct, got %T", t)
	}
	v = v.Elem()

	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	lines := strings.Split(string(data), "\n")
	programVersion, hasProgramVersion := GetProgramThemeVersion(v)
	if hasProgramVersion {
		fileVersionStr := "none"
		var fileVersion int64
		hasFileVersion := false
		invalidFileVersion := false

		for _, raw := range lines {
			line := strings.TrimSpace(raw)
			if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
				continue
			}
			key, val, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			if strings.TrimSpace(key) == "Version" {
				fileVersionStr = strings.TrimSpace(val)
				parsed, err := strconv.ParseInt(fileVersionStr, 10, 64)
				if err != nil {
					invalidFileVersion = true
				} else {
					fileVersion = parsed
					hasFileVersion = true
				}
				break
			}
		}

		if invalidFileVersion || !hasFileVersion || fileVersion != programVersion {
			LOG.Warn("theme.ini version mismatch (file: %s, program: %d), commenting out old theme and appending default", fileVersionStr, programVersion)
			return MigrateThemeFile(path, string(data), v, fileVersionStr, programVersion)
		}
	}

	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}

		key, val, ok := strings.Cut(line, "=")
		if !ok {
			LOG.Info("theme.ini:%d: invalid line %q", i+1, line)
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		err := SetThemeValue(v, key, val)
		if err != nil {
			LOG.Warn("theme.ini:%d: %s: %v", i+1, key, err)
		}
	}

	return nil
}

// loads or creates theme.ini
func InitTheme(configPath string, t any) error {
	themePath := filepath.Join(configPath, "theme.ini")
	_, err := os.Stat(themePath)
	if errors.Is(err, os.ErrNotExist) {
		LOG.Info("theme file does not exist at %v, creating", themePath)
		return WriteThemeFile(themePath, t)
	}
	if err != nil {
		return err
	}
	LOG.Info("loading theme file at %v", themePath)
	return LoadThemeFile(themePath, t)
}
