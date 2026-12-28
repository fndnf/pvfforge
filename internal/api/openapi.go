package api

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"time"

	"pvfforge/internal/mcp"
)

type object = map[string]any

// openAPIDocument describes v1Routes as an OpenAPI 3.1 document.
func openAPIDocument(version string) ([]byte, error) {
	schemas := schemaSet{}
	schemas["Error"] = object{
		"type": "object", "required": []string{"ok", "error", "code"},
		"properties": object{
			"ok":      object{"const": false},
			"error":   object{"type": "string", "description": "What went wrong."},
			"code":    object{"type": "string", "description": "Stable identifier, e.g. not_found, or that of the guard that refused an edit."},
			"details": object{"description": "Structured details, e.g. the GuardError that refused an edit. If it has an ack, repeating the request with that ack confirms it."},
		},
	}
	failure := func(desc string) object {
		return object{"description": desc, "content": object{"application/json": object{"schema": ref("Error")}}}
	}

	paths := object{}
	for _, rt := range v1Routes {
		op := object{
			"operationId": strings.NewReplacer("/", "_", "-", "_", ".", "_").Replace(strings.ToLower(rt.method) + rt.path),
			"summary":     rt.summary, "tags": []string{rt.tag},
		}
		if len(rt.params) > 0 {
			var params []object
			for _, p := range rt.params {
				params = append(params, object{
					"name": p.name, "in": "query", "required": p.required, "description": p.doc, "schema": object{"type": p.typ},
				})
			}
			op["parameters"] = params
		}
		if rt.body != nil {
			op["requestBody"] = object{"required": true, "content": object{"application/json": object{"schema": mcp.InputSchema(rt.body)}}}
		}

		content := object{}
		if rt.png {
			content["image/png"] = object{}
		}
		if rt.data == nil {
			content["application/json"] = object{"schema": object{"type": "object"}}
		} else {
			content["application/json"] = object{"schema": object{
				"type": "object", "required": []string{"ok", "data"},
				"properties": object{"ok": object{"const": true}, "data": schemas.of(rt.data)},
			}}
		}
		responses := object{"200": object{"description": "Success.", "content": content}}
		if rt.public {
			op["security"] = []object{}
		} else {
			responses["400"] = failure("Invalid parameters or request.")
			responses["401"] = failure("Missing or invalid API token.")
			responses["404"] = failure("The file, code, image or article does not exist.")
			responses["409"] = failure("Nothing suitable is loaded, or the request conflicts with the current state.")
			responses["500"] = failure("Internal or disk error.")
		}
		if rt.mutates {
			responses["403"] = failure("The server is read-only, or does not allow this operation.")
			responses["422"] = failure("A write gate, the script compiler or the validation refused the change. Nothing was changed.")
		}
		op["responses"] = responses
		paths[v1Prefix+rt.path] = object{strings.ToLower(rt.method): op}
	}

	return json.Marshal(object{
		"openapi": "3.1.0",
		"info": object{
			"title": "PvfForge API", "version": version,
			"description": "Read and safely edit the open DNF Script.pvf. Edits are staged and never touch the original PVF.",
		},
		"servers": []object{{"url": "/"}},
		// Both schemes and {}: a token is only needed if the server was started with one.
		"security": []object{{"bearer": []string{}}, {"apiKey": []string{}}, {}},
		"paths":    paths,
		"components": object{
			"schemas": schemas,
			"securitySchemes": object{
				"bearer": object{"type": "http", "scheme": "bearer"},
				"apiKey": object{"type": "apiKey", "in": "header", "name": http.CanonicalHeaderKey("X-API-Key")},
			},
		},
	})
}

func ref(name string) object { return object{"$ref": "#/components/schemas/" + name} }

// schemaSet collects the schemas of the response types by name.
type schemaSet object

func (set schemaSet) of(t reflect.Type) object {
	if t.Implements(reflect.TypeFor[json.Marshaler]()) {
		if t == reflect.TypeFor[time.Time]() {
			return object{"type": "string", "format": "date-time"}
		}
		return object{}
	}
	switch t.Kind() {
	case reflect.Pointer:
		return set.of(t.Elem())
	case reflect.Bool:
		return object{"type": "boolean"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return object{"type": "integer"}
	case reflect.Float32, reflect.Float64:
		return object{"type": "number"}
	case reflect.String:
		return object{"type": "string"}
	case reflect.Slice, reflect.Array:
		if t.Elem().Kind() == reflect.Uint8 {
			return object{"type": "string", "contentEncoding": "base64"}
		}
		return object{"type": []string{"array", "null"}, "items": set.of(t.Elem())}
	case reflect.Map:
		return object{"type": []string{"object", "null"}, "additionalProperties": set.of(t.Elem())}
	case reflect.Struct:
		if t.Name() == "" {
			return set.properties(t)
		}
		name := t.String()
		if _, ok := set[name]; !ok {
			set[name] = object{} // ends the recursion of types containing themselves
			set[name] = set.properties(t)
		}
		return ref(name)
	}
	return object{}
}

func (set schemaSet) properties(t reflect.Type) object {
	props := object{}
	for _, f := range reflect.VisibleFields(t) {
		tag, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if tag == "-" || !f.IsExported() || f.Anonymous && tag == "" {
			continue
		}
		if tag == "" {
			tag = f.Name
		}
		if _, outer := props[tag]; outer && len(f.Index) > 1 {
			continue // hidden by a field of the embedding type
		}
		props[tag] = set.of(f.Type)
	}
	return object{"type": "object", "properties": props}
}
