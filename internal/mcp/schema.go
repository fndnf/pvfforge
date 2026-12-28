package mcp

import (
	"reflect"
	"strings"

	"pvfforge/internal/mcp/ops"
	"pvfforge/internal/pvf"
	"pvfforge/internal/pvfpkg"
	"pvfforge/internal/slimming"
	"pvfforge/internal/workspace"
)

type schema map[string]any

func prop(typ, desc string) schema { return schema{"type": typ, "description": desc} }

func array(items any, desc string) schema {
	s := schema{"type": "array", "items": items}
	if desc != "" {
		s["description"] = desc
	}
	return s
}

func object(props schema, required ...string) schema {
	s := schema{"type": "object", "properties": props, "additionalProperties": false}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

var foreignSchemas = map[reflect.Type]schema{
	reflect.TypeFor[workspace.PatchValue](): object(schema{
		"string": prop("string", "String value."),
		"int":    prop("integer", "Integer value."),
		"float":  prop("number", "Float value."),
	}),
	reflect.TypeFor[pvf.LstPatchOp](): object(schema{
		"action":   schema{"type": "string", "enum": []string{"add", "set", "delete"}, "description": "add registers a new code (fails if taken); set updates an existing registration (requires old_path when repointing); delete removes it."},
		"code":     prop("integer", "Numeric code."),
		"rel_path": prop("string", "Script path for add/set, relative to the directory of the .lst file or in full."),
		"old_path": prop("string", "Current registered path, required by set when repointing an existing code to a different file."),
	}, "action", "code"),
	reflect.TypeFor[slimming.LstRef](): object(schema{
		"lst_path": prop("string", "Registry file, e.g. equipment/equipment.lst."),
		"code":     prop("integer", "Numeric code."),
	}, "lst_path", "code"),
	reflect.TypeFor[pvfpkg.TextPatchSpec](): object(schema{
		"path":    prop("string", "Target plain-text PVF path, e.g. sqr/loadstate.nut."),
		"mode":    schema{"type": "string", "enum": []string{"append", "prepend"}, "description": "Insert position (default append)."},
		"content": prop("string", "Text block to insert."),
		"marker":  prop("string", "Optional marker tag."),
		"note":    prop("string", "Patch note."),
	}, "path", "content"),
	reflect.TypeFor[pvfpkg.LooseFileOverride](): object(schema{
		"source_path": prop("string", "Relative source path from scan."),
		"target_path": prop("string", "Target PVF path."),
		"skip":        prop("boolean", "Exclude this file."),
	}, "source_path"),
	reflect.TypeFor[pvfpkg.EntrySpec](): object(schema{
		"registry": prop("string", "Registry key, e.g. equipment or stackable."),
		"lst_path": prop("string", "Optional .lst path."),
		"code":     prop("integer", "Original numeric code."),
		"path":     prop("string", "Target PVF path."),
		"name":     prop("string", "Optional item name."),
		"category": prop("string", "Optional category."),
	}, "registry", "code", "path"),
}

func init() {
	foreignSchemas[reflect.TypeFor[workspace.FieldPatch]()] = object(schema{
		"section":    prop("string", "Section tag, e.g. [name] or [minimum level]."),
		"strings":    array(schema{"type": "string"}, "String values. strings, ints and floats are written in this order, which suits [name] or [icon] (path, frame)."),
		"ints":       array(schema{"type": "integer"}, "Integer values."),
		"floats":     array(schema{"type": "number"}, "Float values."),
		"values":     array(foreignSchemas[reflect.TypeFor[workspace.PatchValue]()], "Use instead of the above when types interleave, e.g. [skill levelup]. Each entry sets exactly one of string, int or float."),
		"closed":     prop("boolean", "Write a closing [/section] tag. Existing closing tags are always kept."),
		"occurrence": prop("integer", "1-based occurrence index when a section repeats."),
		"duplicates":     schema{"type": "string", "enum": []string{"last", "collapse"}, "description": "Required when patching a repeated section without occurrence: collapse merges duplicates into one effective section (recommended for [need material]/[price]); last edits only the final occurrence."},
		"delete":         prop("boolean", "Remove the section (with duplicates:\"collapse\" removes all occurrences)."),
		"top_level_only": prop("boolean", "Only match top-level sections; never fall back to nested blocks like [pvp] or [if]."),
	}, "section")
}

// InputSchema returns the JSON schema of a request type of package ops.
func InputSchema(t reflect.Type) map[string]any { return schemaOf(t) }

// DecodeInput decodes a JSON object into req, a pointer to a request type of package ops,
// rejecting unknown and missing fields as a tool call does.
func DecodeInput(raw []byte, req any) error {
	required, _ := schemaOf(reflect.TypeOf(req))["required"].([]string)
	return decodeArgs(raw, required, req)
}

func schemaOf(t reflect.Type) schema {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if s, ok := foreignSchemas[t]; ok {
		return s
	}
	if t == reflect.TypeFor[ops.ItemRef]() {
		return schema{"type": "string"}
	}
	switch t.Kind() {
	case reflect.String:
		return schema{"type": "string"}
	case reflect.Bool:
		return schema{"type": "boolean"}
	case reflect.Int, reflect.Int32, reflect.Int64:
		return schema{"type": "integer"}
	case reflect.Slice:
		return schema{"type": "array", "items": schemaOf(t.Elem())}
	case reflect.Struct:
		props := schema{}
		var required []string
		for f := range t.Fields() {
			name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
			if name == "-" || name == "" {
				continue
			}
			p := schema{}
			for k, v := range schemaOf(f.Type) {
				p[k] = v
			}
			p["description"] = f.Tag.Get("doc")
			if enum := f.Tag.Get("enum"); enum != "" {
				p["enum"] = strings.Split(enum, ",")
			}
			if f.Tag.Get("req") == "true" {
				required = append(required, name)
			}
			props[name] = p
		}
		return object(props, required...)
	}
	panic("mcp: no schema for " + t.String())
}
