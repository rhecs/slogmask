package slogmask

import (
	"encoding/json"
	"reflect"
	"strings"
)

const defaultMask = "****"

// Masker redacts sensitive values in strings and common Go data structures.
type Masker struct {
	rules         []Rule
	sensitiveKeys map[string]struct{}
	mask          string
	maxDepth      int
}

// New creates a Masker with practical defaults for API, log and JSON payloads.
func New(opts ...Option) *Masker {
	m := &Masker{
		rules:         defaultRules(),
		sensitiveKeys: defaultSensitiveKeys(),
		mask:          defaultMask,
		maxDepth:      32,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(m)
		}
	}
	return m
}

// String redacts sensitive fragments in s.
func String(s string) string {
	return New().String(s)
}

// JSON redacts a JSON document and returns compact JSON bytes.
func JSON(data []byte) ([]byte, error) {
	return New().JSON(data)
}

// Value returns a redacted copy of v for maps, slices, structs and primitives.
func Value(v any) any {
	return New().Value(v)
}

// String redacts sensitive fragments in s.
func (m *Masker) String(s string) string {
	if m == nil {
		m = New()
	}
	for _, rule := range m.rules {
		s = rule.apply(s)
	}
	return s
}

// JSON redacts a JSON document and returns compact JSON bytes.
func (m *Masker) JSON(data []byte) ([]byte, error) {
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	out := m.Value(v)
	return json.Marshal(out)
}

// JSONString redacts a JSON document and returns compact JSON text.
func (m *Masker) JSONString(s string) (string, error) {
	b, err := m.JSON([]byte(s))
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Map returns a redacted copy of data.
func (m *Masker) Map(data map[string]any) map[string]any {
	out := make(map[string]any, len(data))
	for k, v := range data {
		out[k] = m.value(k, reflect.ValueOf(v), 0)
	}
	return out
}

// Value returns a redacted copy of v for maps, slices, structs and primitives.
func (m *Masker) Value(v any) any {
	return m.value("", reflect.ValueOf(v), 0)
}

func (m *Masker) value(key string, rv reflect.Value, depth int) any {
	if m == nil {
		m = New()
	}
	if depth > m.maxDepth {
		return m.mask
	}
	if m.isSensitiveKey(key) {
		return m.mask
	}
	if !rv.IsValid() {
		return nil
	}
	for rv.Kind() == reflect.Pointer || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return nil
		}
		rv = rv.Elem()
	}

	switch rv.Kind() {
	case reflect.String:
		return m.String(rv.String())
	case reflect.Bool:
		return rv.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return rv.Uint()
	case reflect.Float32, reflect.Float64:
		return rv.Float()
	case reflect.Map:
		if rv.Type().Key().Kind() != reflect.String {
			return m.String(formatValue(rv.Interface()))
		}
		out := make(map[string]any, rv.Len())
		iter := rv.MapRange()
		for iter.Next() {
			k := iter.Key().String()
			out[k] = m.value(k, iter.Value(), depth+1)
		}
		return out
	case reflect.Slice, reflect.Array:
		out := make([]any, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			out[i] = m.value(key, rv.Index(i), depth+1)
		}
		return out
	case reflect.Struct:
		return m.structValue(rv, depth+1)
	default:
		if rv.CanInterface() {
			return m.String(formatValue(rv.Interface()))
		}
		return m.mask
	}
}

func (m *Masker) structValue(rv reflect.Value, depth int) map[string]any {
	rt := rv.Type()
	out := make(map[string]any, rv.NumField())
	for i := 0; i < rv.NumField(); i++ {
		field := rt.Field(i)
		if field.PkgPath != "" {
			continue
		}
		name, ok := jsonFieldName(field)
		if !ok {
			continue
		}
		out[name] = m.value(name, rv.Field(i), depth+1)
	}
	return out
}

func (m *Masker) isSensitiveKey(key string) bool {
	key = normalizeKey(key)
	if key == "" {
		return false
	}
	if _, ok := m.sensitiveKeys[key]; ok {
		return true
	}
	for sensitive := range m.sensitiveKeys {
		if len(sensitive) >= 4 && strings.Contains(key, sensitive) {
			return true
		}
	}
	return false
}

func defaultSensitiveKeys() map[string]struct{} {
	keys := []string{
		"password", "passwd", "pwd",
		"token", "access_token", "refresh_token", "id_token",
		"secret", "secret_key", "client_secret",
		"authorization", "auth", "cookie", "set_cookie",
		"api_key", "apikey", "app_key", "private_key",
		"access_key", "accesskey", "ak",
		"secret_access_key", "secretkey", "sk",
		"credential", "credentials",
	}
	out := make(map[string]struct{}, len(keys))
	for _, key := range keys {
		out[key] = struct{}{}
	}
	return out
}

func normalizeKey(key string) string {
	key = strings.TrimSpace(strings.ToLower(key))
	key = strings.ReplaceAll(key, "-", "_")
	key = strings.ReplaceAll(key, ".", "_")
	return key
}
