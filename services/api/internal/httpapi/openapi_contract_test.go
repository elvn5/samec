package httpapi

import (
	"net/http"
	"regexp"
	"sort"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"samec/api/openapi"
)

var ginParam = regexp.MustCompile(`:([A-Za-z0-9_]+)`)

// TestRoutesMatchOpenAPI keeps the router and openapi/openapi.yaml in sync:
// every route must be documented and every documented operation must exist.
func TestRoutesMatchOpenAPI(t *testing.T) {
	var doc struct {
		Paths map[string]map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(openapi.Spec, &doc); err != nil {
		t.Fatalf("parse openapi.yaml: %v", err)
	}

	methods := map[string]bool{"get": true, "post": true, "put": true, "patch": true, "delete": true}
	inSpec := map[string]bool{}
	for path, ops := range doc.Paths {
		for m := range ops {
			if methods[m] {
				inSpec[strings.ToUpper(m)+" "+path] = true
			}
		}
	}

	inRouter := map[string]bool{}
	for _, r := range testServer().Routes() {
		if r.Method == http.MethodHead || r.Method == http.MethodOptions {
			continue
		}
		inRouter[r.Method+" "+ginParam.ReplaceAllString(r.Path, "{$1}")] = true
	}

	var missingInSpec, missingInRouter []string
	for k := range inRouter {
		if !inSpec[k] {
			missingInSpec = append(missingInSpec, k)
		}
	}
	for k := range inSpec {
		if !inRouter[k] {
			missingInRouter = append(missingInRouter, k)
		}
	}
	sort.Strings(missingInSpec)
	sort.Strings(missingInRouter)
	if len(missingInSpec) > 0 {
		t.Errorf("routes not documented in openapi.yaml:\n  %s", strings.Join(missingInSpec, "\n  "))
	}
	if len(missingInRouter) > 0 {
		t.Errorf("operations in openapi.yaml without a route:\n  %s", strings.Join(missingInRouter, "\n  "))
	}
}

func TestOpenAPIServed(t *testing.T) {
	w := do(testServer(), http.MethodGet, "/api/v1/openapi.yaml", nil)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "openapi: 3.1.0") {
		t.Fatalf("status %d, body starts %q", w.Code, w.Body.String()[:min(40, w.Body.Len())])
	}
}
