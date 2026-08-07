package query

import (
	"net/url"
	"reflect"
	"testing"
)

func TestToQuery(t *testing.T) {
	type EmbeddedParams struct {
		Limit  *int `url:"limit,omitempty"`
		Offset *int `url:"offset,omitempty"`
	}

	type params struct {
		EmbeddedParams
		Status   *string  `url:"status,omitempty"`
		Count    int      `url:"count"`
		Enabled  bool     `url:"enabled"`
		Q        string   `url:"q"`
		Labels   []string `url:"label"`
		NilSlice []string `url:"nil_slice,omitempty"`
		NilPtr   *string  `url:"nil_ptr,omitempty"`
	}

	limit := 25
	status := "open"

	tests := []struct {
		name string
		in   any
		want url.Values
	}{
		{
			name: "all fields present",
			in: params{
				EmbeddedParams: EmbeddedParams{Limit: &limit},
				Status:         &status,
				Count:          3,
				Enabled:        true,
				Q:              "hello world",
				Labels:         []string{"a", "b"},
			},
			want: url.Values{
				"limit":   {"25"},
				"status":  {"open"},
				"count":   {"3"},
				"enabled": {"true"},
				"q":       {"hello world"},
				"label":   {"a", "b"},
			},
		},
		{
			name: "explicit zeros sent for non-omitempty fields",
			in: params{
				Count: 0,
				Q:     "",
			},
			want: url.Values{
				"count":   {"0"},
				"enabled": {"false"},
				"q":       {""},
			},
		},
		{
			name: "non-omitempty zeros are still sent",
			in: params{
				Count:   0,
				Enabled: false,
				Q:       "",
			},
			want: url.Values{
				"count":   {"0"},
				"enabled": {"false"},
				"q":       {""},
			},
		},
		{
			name: "empty struct produces empty values",
			in:   params{},
			want: url.Values{
				"count":   {"0"},
				"enabled": {"false"},
				"q":       {""},
			},
		},
		{
			name: "nil input",
			in:   nil,
			want: url.Values{},
		},
		{
			name: "pointer to struct",
			in: &params{
				Count: 1,
			},
			want: url.Values{
				"count":   {"1"},
				"enabled": {"false"},
				"q":       {""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ToQuery(tt.in)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ToQuery() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestToQueryScalarKinds(t *testing.T) {
	type scalars struct {
		I8  int8    `url:"i8"`
		I16 int16   `url:"i16"`
		I32 int32   `url:"i32"`
		I64 int64   `url:"i64"`
		U   uint64  `url:"u"`
		F   float64 `url:"f"`
	}
	got := ToQuery(scalars{I8: -1, I16: 2, I32: 3, I64: 4, U: 5, F: 1.5})
	want := url.Values{
		"i8": {"-1"}, "i16": {"2"}, "i32": {"3"}, "i64": {"4"}, "u": {"5"}, "f": {"1.5"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ToQuery() = %v, want %v", got, want)
	}
}
