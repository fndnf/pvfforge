package ops

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"unicode"

	"pvfforge/internal/domain"
	"pvfforge/internal/pvf"
)

type treeObject struct {
	keys   []string
	values []any
}

type (
	treeList  []any
	treeTuple []any
)

func (o *treeObject) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, k := range o.keys {
		if i > 0 {
			b.WriteByte(',')
		}
		v, err := encodeTree(o.values[i])
		if err != nil {
			return nil, err
		}
		fmt.Fprintf(&b, "%q:%s", k, v)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

func encodeTree(v any) (json.RawMessage, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSpace(b.Bytes()), nil
}

func newTree(v any) any { return treeOf(reflect.ValueOf(v)) }

func treeOf(v reflect.Value) any {
	if v.Type() == reflect.TypeFor[domain.Value]() {
		return scriptValue(v.Interface().(domain.Value))
	}
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return nil
		}
		return treeOf(v.Elem())
	case reflect.Struct:
		o := &treeObject{}
		for f, field := range v.Fields() {
			if f.IsExported() {
				o.keys = append(o.keys, snakeCase(f.Name))
				o.values = append(o.values, treeOf(field))
			}
		}
		return o
	case reflect.Slice, reflect.Array:
		list := make([]any, v.Len())
		for i := range list {
			list[i] = treeOf(v.Index(i))
		}
		if v.Kind() == reflect.Array {
			return treeTuple(list)
		}
		return treeList(list)
	case reflect.Float32, reflect.Float64:
		return number(v.Float())
	}
	return v.Interface()
}

func scriptValue(v domain.Value) any {
	switch v.Type {
	case pvf.TokenSection:
		return &treeObject{[]string{"tag"}, []any{v.Str}}
	case pvf.TokenString, pvf.TokenCommand, pvf.TokenCommandSeparator, pvf.TokenStringLink:
		return v.Str
	}
	return number(v.Num)
}

func number(f float64) any {
	switch {
	case math.IsNaN(f) || math.IsInf(f, 0):
		return nil
	case f == math.Trunc(f) && math.Abs(f) < 1<<53:
		return int64(f)
	case float64(float32(f)) == f:
		return json.Number(strconv.FormatFloat(f, 'g', -1, 32))
	}
	return f
}

func snakeCase(name string) string {
	r := []rune(name)
	var sb strings.Builder
	for i, c := range r {
		if unicode.IsUpper(c) && i > 0 {
			plural := i+2 == len(r) && r[i+1] == 's'
			if !unicode.IsUpper(r[i-1]) || i+1 < len(r) && unicode.IsLower(r[i+1]) && !plural {
				sb.WriteByte('_')
			}
		}
		sb.WriteRune(unicode.ToLower(c))
	}
	return sb.String()
}

func selectTree(v any, where string) (any, error) {
	if where == "" {
		return v, nil
	}
	at := ""
	for key := range strings.SplitSeq(where, ".") {
		var next any
		found := false
		var hint string
		switch n := v.(type) {
		case *treeObject:
			for i, k := range n.keys {
				if k == key {
					next, found = n.values[i], true
				}
			}
			hint = "available: " + strings.Join(n.keys, ", ")
		case treeList:
			next, found = elementAt(n, key)
			hint = fmt.Sprintf("a list of %d elements, counted from 0", len(n))
		case treeTuple:
			next, found = elementAt(n, key)
			hint = fmt.Sprintf("a list of %d elements, counted from 0", len(n))
		default:
			hint = "a single value"
		}
		if !found {
			if at == "" {
				at = "the data"
			}
			return nil, fmt.Errorf("select: no %q in %s (%s)", key, at, hint)
		}
		if v = next; at == "" {
			at = key
		} else {
			at += "." + key
		}
	}
	return v, nil
}

func elementAt(list []any, key string) (any, bool) {
	i, err := strconv.Atoi(key)
	if err != nil || i < 0 || i >= len(list) {
		return nil, false
	}
	return list[i], true
}

type treePager struct {
	limit int
	cut   map[string]int
}

func (p *treePager) page(v any, where string, offset int) any {
	join := func(key string) string {
		if where == "" {
			return key
		}
		return where + "." + key
	}
	switch n := v.(type) {
	case *treeObject:
		out := &treeObject{keys: n.keys, values: make([]any, len(n.values))}
		for i, child := range n.values {
			if _, isList := child.(treeList); isList {
				out.values[i] = p.page(child, join(n.keys[i]), offset)
			} else {
				out.values[i] = p.page(child, join(n.keys[i]), 0)
			}
		}
		return out
	case treeList:
		from := min(max(offset, 0), len(n))
		to := len(n)
		if p.limit > 0 {
			to = min(to, from+p.limit)
		}
		if from > 0 || to < len(n) {
			p.cut[where] = len(n)
		}
		out := make(treeList, 0, to-from)
		for i := from; i < to; i++ {
			out = append(out, p.page(n[i], join(strconv.Itoa(i)), 0))
		}
		return out
	case treeTuple:
		out := make(treeTuple, len(n))
		for i, child := range n {
			out[i] = p.page(child, join(strconv.Itoa(i)), 0)
		}
		return out
	}
	return v
}
