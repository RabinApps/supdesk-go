// Package query serializes params structs into URL query values using `url`
// struct tags. It is internal to the SDK — the parent package builds the
// queries that ship over the wire.
package query

import (
	"net/url"
	"reflect"
	"strconv"
	"strings"
)

// ToQuery serializes a params struct into url.Values using `url` struct tags.
//
// Fields tagged `url:"name,omitempty"` are omitted when zero — the Go answer
// to the Node rule of "drop undefined, keep null/false/0". A caller that
// genuinely needs to send an explicit zero or false uses a pointer field.
// Repeated slice fields are emitted as repeated keys (`?labels=a&labels=b`).
func ToQuery(v any) url.Values {
	q := make(url.Values)
	encodeStruct(q, reflect.ValueOf(v))
	return q
}

func encodeStruct(q url.Values, rv reflect.Value) {
	for rv.IsValid() && (rv.Kind() == reflect.Pointer || rv.Kind() == reflect.Interface) {
		if rv.IsNil() {
			return
		}
		rv = rv.Elem()
	}
	if !rv.IsValid() || rv.Kind() != reflect.Struct {
		return
	}

	t := rv.Type()
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.PkgPath != "" {
			continue
		}

		tag := f.Tag.Get("url")
		name, opts, _ := strings.Cut(tag, ",")
		if name == "-" {
			continue
		}

		fv := rv.Field(i)

		if name == "" {
			// Embedded struct without its own tag: recurse into it.
			if f.Anonymous {
				encodeStruct(q, fv)
			}
			continue
		}

		omitEmpty := false
		for _, o := range strings.Split(opts, ",") {
			if o == "omitempty" {
				omitEmpty = true
			}
		}
		if omitEmpty && fv.IsZero() {
			continue
		}

		appendQueryValue(q, name, fv)
	}
}

func appendQueryValue(q url.Values, name string, rv reflect.Value) {
	for rv.IsValid() && (rv.Kind() == reflect.Pointer || rv.Kind() == reflect.Interface) {
		if rv.IsNil() {
			return
		}
		rv = rv.Elem()
	}
	if !rv.IsValid() {
		return
	}

	switch rv.Kind() {
	case reflect.String:
		q.Add(name, rv.String())
	case reflect.Bool:
		q.Add(name, strconv.FormatBool(rv.Bool()))
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		q.Add(name, strconv.FormatInt(rv.Int(), 10))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		q.Add(name, strconv.FormatUint(rv.Uint(), 10))
	case reflect.Float32, reflect.Float64:
		q.Add(name, strconv.FormatFloat(rv.Float(), 'g', -1, 64))
	case reflect.Slice:
		if rv.IsNil() {
			return
		}
		for i := 0; i < rv.Len(); i++ {
			appendQueryValue(q, name, rv.Index(i))
		}
	}
}
