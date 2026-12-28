package ops

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"slices"
	"strconv"
	"strings"

	"pvfforge/internal/domain"
	"pvfforge/internal/index"
	"pvfforge/internal/pvf"
	"pvfforge/internal/workspace"
)

type ItemRef string

func (r *ItemRef) UnmarshalJSON(data []byte) error {
	var n json.Number
	if len(data) > 0 && data[0] != '"' && json.Unmarshal(data, &n) == nil {
		*r = ItemRef(n)
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return errors.New("expected a virtual path or a numeric code")
	}
	*r = ItemRef(s)
	return nil
}

func (r ItemRef) code() (int32, bool) {
	n, err := strconv.ParseInt(strings.TrimSpace(string(r)), 10, 32)
	return int32(n), err == nil
}

func DecodeStrict(data []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return errors.New("unexpected data after the JSON value")
	}
	return nil
}

func DecodeList[T any](data []byte) ([]T, error) {
	if trimmed := bytes.TrimSpace(data); len(trimmed) > 0 && trimmed[0] != '[' {
		var one T
		if err := DecodeStrict(data, &one); err != nil {
			return nil, err
		}
		return []T{one}, nil
	}
	var many []T
	if err := DecodeStrict(data, &many); err != nil {
		return nil, err
	}
	return many, nil
}

var allCategories = append(slices.Clone(domain.AllBusinessCategories),
	domain.CategoryPassiveObject, domain.CategoryScript, domain.CategoryOther)

func checkCategory(c string) (domain.Category, error) {
	cat := domain.Category(strings.ToLower(strings.TrimSpace(c)))
	if cat != "" && !slices.Contains(allCategories, cat) {
		return "", fmt.Errorf("unknown category %q (expected one of %v)", c, allCategories)
	}
	return cat, nil
}

// ErrNotFound matches (with errors.Is) every error about a path or code the archive does not have.
var ErrNotFound = errors.New("not found")

type notFoundError string

func (e notFoundError) Error() string        { return string(e) }
func (e notFoundError) Is(target error) bool { return target == ErrNotFound }

func notFound(p, where string) error {
	return notFoundError(fmt.Sprintf("%q does not exist in the %s; use a file listing or search to find the exact path", p, where))
}

type resolved struct {
	path   string
	item   *domain.ItemSummary
	others []domain.ItemSummary
}

type provider struct {
	name  string
	has   func(string) bool
	index func() (*index.Index, error)
}

func primary(ws *workspace.Workspace) provider {
	return provider{"PVF", ws.Has, ws.Index}
}

func reference(ws *workspace.Workspace) provider {
	return provider{"reference PVF", ws.Ref().Has, ws.RefIndex}
}

func (p provider) resolve(ref ItemRef, registry, category string) (resolved, error) {
	cat, err := checkCategory(category)
	if err != nil {
		return resolved{}, err
	}
	code, isCode := ref.code()
	if !isCode {
		norm := pvf.NormalizePath(string(ref))
		if norm == "" {
			return resolved{}, errors.New("a virtual path or numeric code is required")
		}
		if !p.has(norm) {
			return resolved{}, notFound(norm, p.name)
		}
		return resolved{path: norm}, nil
	}

	idx, err := p.index()
	if err != nil {
		return resolved{}, err
	}
	var matches []domain.ItemSummary
	for _, it := range idx.LookupByCode(code, cat) {
		if registry != "" && !strings.EqualFold(it.Registry, strings.TrimSpace(registry)) {
			continue
		}
		if p.has(it.Path) && !slices.ContainsFunc(matches, func(o domain.ItemSummary) bool { return o.Path == it.Path }) {
			matches = append(matches, it)
		}
	}
	if len(matches) == 0 {
		return resolved{}, notFoundError(fmt.Sprintf("code %d is not registered to an existing file in the %s%s", code, p.name, filterHint(registry, category)))
	}
	pick := 0
	if len(matches) > 1 {
		isItem := func(it domain.ItemSummary) bool {
			return it.Registry == "equipment" || it.Registry == "stackable"
		}
		pick = slices.IndexFunc(matches, isItem)
		if pick < 0 || slices.ContainsFunc(matches[pick+1:], isItem) {
			var list []string
			for _, it := range matches[:min(len(matches), 10)] {
				list = append(list, fmt.Sprintf("%s (%s %q)", it.Path, it.Registry, it.Name))
			}
			return resolved{}, fmt.Errorf("code %d is ambiguous; use a path or name the registry: %s", code, strings.Join(list, ", "))
		}
	}
	it := matches[pick]
	return resolved{path: it.Path, item: &it, others: slices.Delete(matches, pick, pick+1)}, nil
}

func filterHint(registry, category string) string {
	var parts []string
	if registry != "" {
		parts = append(parts, "registry "+registry)
	}
	if category != "" {
		parts = append(parts, "category "+category)
	}
	if len(parts) == 0 {
		return ""
	}
	return " (" + strings.Join(parts, ", ") + ")"
}

func registryLst(ws *workspace.Workspace, registry string) (string, error) {
	key := pvf.NormalizePath(registry)
	if key == "" {
		return "", errors.New("registry is required, e.g. equipment, stackable or skill/swordmanskill")
	}
	if strings.HasSuffix(key, ".lst") {
		if !ws.Has(key) {
			return "", notFound(key, "PVF")
		}
		return key, nil
	}
	if p := key + "/" + key + ".lst"; ws.Has(p) {
		return p, nil
	}
	idx, err := ws.Index()
	if err != nil {
		return "", err
	}
	if reg, ok := idx.Registry(key); ok {
		return reg.LstPath, nil
	}
	var keys []string
	for _, r := range idx.Registries() {
		keys = append(keys, r.Key)
	}
	return "", fmt.Errorf("unknown registry %q (available: %s)", registry, strings.Join(keys, ", "))
}

func inRegistry(lstPath, p string) string {
	norm, dir := pvf.NormalizePath(p), path.Dir(lstPath)
	if norm == "" || dir == "." || strings.HasPrefix(norm, dir+"/") {
		return norm
	}
	return dir + "/" + norm
}
