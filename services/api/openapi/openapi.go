// Package openapi embeds the API contract so it can be served and tested.
package openapi

import _ "embed"

//go:embed openapi.yaml
var Spec []byte
