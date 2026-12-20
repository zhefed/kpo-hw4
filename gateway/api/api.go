// Package api — описание внешнего API (OpenAPI 3).
package api

import _ "embed"

//go:embed openapi.yaml
var Spec []byte
