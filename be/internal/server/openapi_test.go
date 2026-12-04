package server

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// The spec test (ADR-0006): be/openapi.json is written by hand, and this test
// fails when it drifts from the registered routes or from the json tags of
// their request and response structs.

type openAPI struct {
	Paths      map[string]map[string]operation `json:"paths"`
	Components struct {
		Schemas map[string]*schema `json:"schemas"`
	} `json:"components"`
}

type operation struct {
	RequestBody *struct {
		Content map[string]struct {
			Schema *schema `json:"schema"`
		} `json:"content"`
	} `json:"requestBody"`
	Responses map[string]struct {
		Content map[string]struct {
			Schema *schema `json:"schema"`
		} `json:"content"`
	} `json:"responses"`
}

type schema struct {
	Ref        string             `json:"$ref"`
	Type       string             `json:"type"`
	Properties map[string]*schema `json:"properties"`
	Items      *schema            `json:"items"`
}

func loadSpec(t *testing.T) openAPI {
	t.Helper()
	raw, err := os.ReadFile("../../openapi.json")
	if err != nil {
		t.Fatalf("read openapi.json: %v", err)
	}
	var spec openAPI
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatalf("parse openapi.json: %v", err)
	}
	return spec
}

func TestOpenAPIMatchesRoutes(t *testing.T) {
	for _, d := range specDiffs(loadSpec(t), routes()) {
		t.Error(d)
	}
}

func TestOpenAPIProblemMatchesProblemStruct(t *testing.T) {
	spec := loadSpec(t)
	for _, d := range bodyDiffs(spec, "Problem", &schema{Ref: "#/components/schemas/Problem"}, problem{}) {
		t.Error(d)
	}
}

func TestSpecDiffsCatchesMismatches(t *testing.T) {
	type thing struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	type nested struct {
		Thing thing   `json:"thing"`
		List  []thing `json:"list"`
	}
	spec := func() openAPI {
		var s openAPI
		raw := `{
		  "paths": {
		    "/things": {
		      "post": {
		        "requestBody": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/Thing"}}}},
		        "responses": {"201": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/Thing"}}}}}
		      }
		    },
		    "/nested": {
		      "get": {
		        "responses": {"200": {"content": {"application/json": {"schema": {"type": "object", "properties": {
		          "thing": {"$ref": "#/components/schemas/Thing"},
		          "list": {"type": "array", "items": {"$ref": "#/components/schemas/Thing"}}
		        }}}}}}
		      }
		    }
		  },
		  "components": {"schemas": {"Thing": {"type": "object", "properties": {"id": {"type": "string"}, "name": {"type": "string"}}}}}
		}`
		if err := json.Unmarshal([]byte(raw), &s); err != nil {
			t.Fatalf("parse test spec: %v", err)
		}
		return s
	}
	matching := func() []route {
		return []route{
			{method: "POST", path: "/things", request: thing{}, response: thing{}},
			{method: "GET", path: "/nested", response: nested{}},
		}
	}

	if diffs := specDiffs(spec(), matching()); len(diffs) != 0 {
		t.Fatalf("matching spec and routes: diffs = %v, want none", diffs)
	}

	type renamed struct {
		ID       string `json:"id"`
		FullName string `json:"fullName"`
	}
	type nestedRenamed struct {
		Thing thing     `json:"thing"`
		List  []renamed `json:"list"`
	}

	tests := []struct {
		name   string
		mutate func(s *openAPI, rs *[]route)
		want   string
	}{
		{
			name:   "route missing from spec",
			mutate: func(_ *openAPI, rs *[]route) { *rs = append(*rs, route{method: "DELETE", path: "/things/{id}"}) },
			want:   "DELETE /things/{id}",
		},
		{
			name:   "spec route not registered",
			mutate: func(_ *openAPI, rs *[]route) { *rs = (*rs)[1:] },
			want:   "POST /things",
		},
		{
			name:   "response field renamed",
			mutate: func(_ *openAPI, rs *[]route) { (*rs)[0].response = renamed{} },
			want:   "fullName",
		},
		{
			name:   "request field renamed",
			mutate: func(_ *openAPI, rs *[]route) { (*rs)[0].request = renamed{} },
			want:   "fullName",
		},
		{
			name:   "nested array item field renamed",
			mutate: func(_ *openAPI, rs *[]route) { (*rs)[1].response = nestedRenamed{} },
			want:   "list[].fullName",
		},
		{
			name: "spec property missing from struct",
			mutate: func(s *openAPI, _ *[]route) {
				s.Components.Schemas["Thing"].Properties["extra"] = &schema{Type: "string"}
			},
			want: "extra",
		},
		{
			name:   "request body in spec but not in code",
			mutate: func(_ *openAPI, rs *[]route) { (*rs)[0].request = nil },
			want:   "request",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, rs := spec(), matching()
			tt.mutate(&s, &rs)
			diffs := specDiffs(s, rs)
			if !slices.ContainsFunc(diffs, func(d string) bool { return strings.Contains(d, tt.want) }) {
				t.Fatalf("diffs = %q, want one mentioning %q", diffs, tt.want)
			}
		})
	}
}

// specDiffs lists every way spec and rs disagree.
func specDiffs(spec openAPI, rs []route) []string {
	var diffs []string
	registered := map[string]bool{}
	for _, r := range rs {
		key := r.method + " " + r.path
		registered[key] = true
		op, ok := spec.Paths[r.path][strings.ToLower(r.method)]
		if !ok {
			diffs = append(diffs, fmt.Sprintf("%s is registered but missing from openapi.json", key))
			continue
		}
		var reqSchema *schema
		if op.RequestBody != nil {
			reqSchema = op.RequestBody.Content["application/json"].Schema
		}
		diffs = append(diffs, bodyDiffs(spec, key+" request", reqSchema, r.request)...)
		diffs = append(diffs, bodyDiffs(spec, key+" response", successSchema(op), r.response)...)
	}
	for path, ops := range spec.Paths {
		for method := range ops {
			key := strings.ToUpper(method) + " " + path
			if !registered[key] {
				diffs = append(diffs, fmt.Sprintf("%s is in openapi.json but not registered", key))
			}
		}
	}
	slices.Sort(diffs)
	return diffs
}

// successSchema is the JSON schema of the operation's 2xx response, if any.
func successSchema(op operation) *schema {
	codes := make([]string, 0, len(op.Responses))
	for code := range op.Responses {
		codes = append(codes, code)
	}
	slices.Sort(codes)
	for _, code := range codes {
		if strings.HasPrefix(code, "2") {
			if c, ok := op.Responses[code].Content["application/json"]; ok {
				return c.Schema
			}
		}
	}
	return nil
}

func bodyDiffs(spec openAPI, where string, s *schema, body any) []string {
	switch {
	case s == nil && body == nil:
		return nil
	case s == nil:
		return []string{fmt.Sprintf("%s: code has a %T body, openapi.json has no JSON schema", where, body)}
	case body == nil:
		return []string{fmt.Sprintf("%s: openapi.json has a JSON schema, code has no body type", where)}
	}
	return typeDiffs(spec, where, "", resolve(spec, s), reflect.TypeOf(body))
}

func resolve(spec openAPI, s *schema) *schema {
	for s != nil && s.Ref != "" {
		s = spec.Components.Schemas[strings.TrimPrefix(s.Ref, "#/components/schemas/")]
	}
	return s
}

var timeType = reflect.TypeFor[time.Time]()

// typeDiffs compares the json fields of t with the properties of s, recursing
// into nested structs, slices and the schemas they map to.
func typeDiffs(spec openAPI, where, prefix string, s *schema, t reflect.Type) []string {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if s == nil {
		return []string{fmt.Sprintf("%s: %s has no schema in openapi.json", where, orRoot(prefix))}
	}
	switch {
	case t.Kind() == reflect.Slice:
		return typeDiffs(spec, where, prefix+"[]", resolve(spec, s.Items), t.Elem())
	case t.Kind() != reflect.Struct || t == timeType:
		return nil
	}

	var diffs []string
	fields := jsonFields(t)
	for name, ft := range fields {
		ps, ok := s.Properties[name]
		if !ok {
			diffs = append(diffs, fmt.Sprintf("%s: field %s%s is missing from openapi.json", where, dot(prefix), name))
			continue
		}
		diffs = append(diffs, typeDiffs(spec, where, dot(prefix)+name, resolve(spec, ps), ft)...)
	}
	for name := range s.Properties {
		if _, ok := fields[name]; !ok {
			diffs = append(diffs, fmt.Sprintf("%s: openapi.json property %s%s has no json field in %s", where, dot(prefix), name, t))
		}
	}
	return diffs
}

// jsonFields maps each json field name of struct t to its type, as
// encoding/json would name it.
func jsonFields(t reflect.Type) map[string]reflect.Type {
	fields := map[string]reflect.Type{}
	for f := range t.Fields() {
		tag := f.Tag.Get("json")
		if tag == "-" || !f.IsExported() {
			continue
		}
		name, _, _ := strings.Cut(tag, ",")
		if f.Anonymous && name == "" {
			ft := f.Type
			if ft.Kind() == reflect.Pointer {
				ft = ft.Elem()
			}
			if ft.Kind() == reflect.Struct {
				for n, t := range jsonFields(ft) {
					fields[n] = t
				}
				continue
			}
		}
		if name == "" {
			name = f.Name
		}
		fields[name] = f.Type
	}
	return fields
}

func dot(prefix string) string {
	if prefix == "" {
		return ""
	}
	return prefix + "."
}

func orRoot(prefix string) string {
	if prefix == "" {
		return "body"
	}
	return prefix
}
