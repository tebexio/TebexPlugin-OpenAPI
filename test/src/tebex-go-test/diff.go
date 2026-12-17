package tebex_go_test

import (
	"bytes"
	"encoding/json"
	"reflect"
	"sort"
	"strings"
)

// diffResult holds the outcome of comparing a raw API response against the gen
// SDK struct that documents it.
type diffResult struct {
	missing []string // documented as required in the SDK struct but absent from the response
	extra   []string // returned by the API but undocumented (not in the SDK struct)
	notes   []string // informational (empty body, non-object, ...)
}

func (d diffResult) clean() bool { return len(d.missing) == 0 && len(d.extra) == 0 }

// fieldMeta describes one documented json field: its Go type (for recursion) and
// whether it is optional. openapi-generator emits `,omitempty` for optional fields
// and omits it for required ones (including required nullable fields).
type fieldMeta struct {
	typ      reflect.Type
	optional bool
}

// jsonKeys extracts the documented key set from a struct type via its json tags.
func jsonKeys(t reflect.Type) map[string]fieldMeta {
	t = derefToStruct(t)
	keys := map[string]fieldMeta{}
	if t == nil || t.Kind() != reflect.Struct {
		return keys
	}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.PkgPath != "" { // unexported
			continue
		}
		tag := f.Tag.Get("json")
		if tag == "" {
			continue
		}
		parts := strings.Split(tag, ",")
		name := parts[0]
		if name == "" || name == "-" {
			continue
		}
		optional := false
		for _, opt := range parts[1:] {
			if opt == "omitempty" {
				optional = true
			}
		}
		keys[name] = fieldMeta{typ: f.Type, optional: optional}
	}
	return keys
}

// derefToStruct unwraps pointer/slice/array layers and returns the underlying
// struct type, or nil if there is no documented struct underneath. The gen
// Nullable* wrappers (e.g. NullableString) have no json-tagged fields and are
// treated as leaves.
func derefToStruct(t reflect.Type) reflect.Type {
	for t != nil {
		switch t.Kind() {
		case reflect.Ptr, reflect.Slice, reflect.Array:
			t = t.Elem()
		case reflect.Struct:
			if strings.HasPrefix(t.Name(), "Nullable") {
				return nullableInner(t)
			}
			return t
		default:
			return nil
		}
	}
	return nil
}

// nullableInner returns the model wrapped by a gen NullableX struct (its
// unexported `value *X` field), or nil for scalar wrappers.
func nullableInner(t reflect.Type) reflect.Type {
	f, ok := t.FieldByName("value")
	if !ok {
		return nil
	}
	inner := f.Type
	for inner.Kind() == reflect.Ptr {
		inner = inner.Elem()
	}
	if inner.Kind() != reflect.Struct {
		return nil
	}
	return derefToStruct(inner)
}

// diffKeys compares a raw JSON response body against the json tags of `expected`
// (a zero value of the response model; for array responses, the item model).
// Unlike the Headless suite there is no {"data": ...} unwrapping: the Plugin
// API's envelopes are documented as models of their own. Every element of every
// array is checked, recursively when recurse is true, with prefixed names (e.g.
// "categories[].packages[].id").
func diffKeys(expected any, raw []byte, recurse bool) diffResult {
	var res diffResult
	if expected == nil {
		return res // no-body operation; nothing to diff
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		res.notes = append(res.notes, "empty response body, cannot diff keys")
		return res
	}
	var top any
	if err := json.Unmarshal(raw, &top); err != nil {
		res.notes = append(res.notes, "unparseable (non-JSON) body, cannot diff keys")
		return res
	}

	t := reflect.TypeOf(expected)
	switch v := top.(type) {
	case map[string]any:
		diffInto(&res, t, v, "", recurse)
	case []any:
		if len(v) == 0 {
			res.notes = append(res.notes, "empty array, cannot diff keys")
		}
		for _, el := range v {
			if m, ok := el.(map[string]any); ok {
				diffInto(&res, t, m, "[].", recurse)
			}
		}
	default:
		res.notes = append(res.notes, "non-object JSON body, cannot diff keys")
	}
	res.missing = dedupe(res.missing)
	res.extra = dedupe(res.extra)
	sort.Strings(res.missing)
	sort.Strings(res.extra)
	return res
}

// diffInto compares one struct type against one decoded JSON object, recording
// missing/extra keys (prefixed) and optionally recursing into nested structs.
func diffInto(res *diffResult, t reflect.Type, objMap map[string]any, prefix string, recurse bool) {
	expected := jsonKeys(t)

	for name, meta := range expected {
		if meta.optional {
			continue
		}
		if _, ok := objMap[name]; !ok {
			res.missing = append(res.missing, prefix+name)
		}
	}
	for name := range objMap {
		if _, ok := expected[name]; !ok {
			res.extra = append(res.extra, prefix+name)
		}
	}

	if !recurse {
		return
	}
	for name, meta := range expected {
		val, present := objMap[name]
		if !present {
			continue
		}
		st := derefToStruct(meta.typ)
		if st == nil {
			continue
		}
		switch v := val.(type) {
		case map[string]any:
			diffInto(res, st, v, prefix+name+".", recurse)
		case []any:
			for _, el := range v {
				if nested, ok := el.(map[string]any); ok {
					diffInto(res, st, nested, prefix+name+"[].", recurse)
				}
			}
		}
	}
}

func dedupe(s []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, v := range s {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}
