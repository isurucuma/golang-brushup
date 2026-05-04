// Package reflection demonstrates the reflect package:
// inspecting types at runtime, struct tags, and dynamic invocation.
package reflection

import (
	"fmt"
	"reflect"
	"strings"
)

// TypeInfo returns a human-readable description of any value's type.
func TypeInfo(v any) string {
	t := reflect.TypeOf(v)
	if t == nil {
		return "nil"
	}
	return fmt.Sprintf("Kind=%s Type=%s", t.Kind(), t.Name())
}

// IsZero reports whether v is the zero value for its type.
// Generalizes the "is this empty?" check across all types.
func IsZero(v any) bool {
	if v == nil {
		return true
	}
	return reflect.ValueOf(v).IsZero()
}

// ---- Struct tag reading ----
// Struct tags drive many Go frameworks (json, yaml, db, validate).

type User struct {
	ID       int    `json:"id"        db:"user_id"`
	Name     string `json:"name"      db:"full_name"`
	Email    string `json:"email"     db:"email_address"`
	Internal string `json:"-"`
}

// GetJSONFieldNames returns the json tag values for all exported fields.
func GetJSONFieldNames(v any) []string {
	t := reflect.TypeOf(v)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return nil
	}

	var names []string
	for i := range t.NumField() {
		f := t.Field(i)
		tag := f.Tag.Get("json")
		if tag == "-" || tag == "" {
			continue
		}
		// Strip options like ",omitempty"
		name := strings.Split(tag, ",")[0]
		names = append(names, name)
	}
	return names
}

// ---- Dynamic struct inspection ----

// FieldMap returns a map of field names to values for any struct.
func FieldMap(v any) map[string]any {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr {
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return nil
	}

	rt := rv.Type()
	result := make(map[string]any, rv.NumField())
	for i := range rv.NumField() {
		f := rt.Field(i)
		if !f.IsExported() {
			continue
		}
		result[f.Name] = rv.Field(i).Interface()
	}
	return result
}

// ---- Dynamic function calling ----

// Call invokes a function by reflect.Value with the given arguments.
// Panics if args don't match the function signature.
func Call(fn any, args ...any) []any {
	fv := reflect.ValueOf(fn)
	in := make([]reflect.Value, len(args))
	for i, a := range args {
		in[i] = reflect.ValueOf(a)
	}
	out := fv.Call(in)
	results := make([]any, len(out))
	for i, v := range out {
		results[i] = v.Interface()
	}
	return results
}

// ---- Deep copy ----

// DeepCopy creates a shallow copy of a struct pointer.
// For demonstration purposes — use encoding/json or dedicated libs in production.
func DeepCopy[T any](src *T) *T {
	dst := new(T)
	sv := reflect.ValueOf(src).Elem()
	dv := reflect.ValueOf(dst).Elem()
	for i := range sv.NumField() {
		if dv.Field(i).CanSet() {
			dv.Field(i).Set(sv.Field(i))
		}
	}
	return dst
}
