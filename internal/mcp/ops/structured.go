package ops

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"pvfforge/internal/domain"
	"pvfforge/internal/pvf"
	"pvfforge/internal/workspace"
)

type StructuredRequest struct {
	Path   string `json:"path" req:"true" doc:"Virtual path of a script, e.g. itemshop/recipe3.shp, etc/worlddrop.etc or n_quest/job/job_w_09.qst."`
	Kind   string `json:"kind,omitempty" enum:"gift_box,shop,cerashop,independent_drop,drop_list,world_drop,monster_drop,hellparty,quest,dungeon,town,map,skill" doc:"How to interpret the file. Default: detected from its path and sections."`
	Select string `json:"select,omitempty" doc:"Return only this part of the data, e.g. entries.12 or tiers.3.items. List elements are counted from 0."`
	Offset int    `json:"offset,omitempty" doc:"Elements to skip in the selected list, or in every list that is a direct field of the selected object."`
	Limit  int    `json:"limit,omitempty" doc:"Maximum number of elements per list (default 50, at most 1000)."`
}

type StructuredResult struct {
	Path   string `json:"path"`
	Kind   string `json:"kind"`
	Select string `json:"select,omitempty"`
	Offset int    `json:"offset,omitempty"`
	Note   string `json:"note,omitempty"`

	Truncated map[string]int  `json:"truncated,omitempty"`
	Data      json.RawMessage `json:"data"`
}

type structuredKind struct {
	name string

	sections []string
	parse    func(raw []byte, st *pvf.StringTable, sv *pvf.StringView) (data any, note string, err error)
}

func model[T any](parse func([]byte, *pvf.StringTable, *pvf.StringView) (T, error)) func([]byte, *pvf.StringTable, *pvf.StringView) (any, string, error) {
	return func(raw []byte, st *pvf.StringTable, sv *pvf.StringView) (any, string, error) {
		data, err := parse(raw, st, sv)
		return data, "", err
	}
}

var structuredKinds = []structuredKind{
	{"independent_drop", []string{"[independent drop]", "[dungeon drop rate balance]"}, model(domain.ParseIndependentDrop)},
	{"world_drop", []string{"[world drop]"}, model(domain.ParseWorldDrop)},
	{"hellparty", []string{"[hellparty monster group]", "[hellparty basic values]"}, model(domain.ParseHellParty)},
	{"dungeon", []string{"[maze info]"}, model(domain.ParseDungeon)},
	{"quest", []string{"[reward int data]", "[reward selection int data]", "[pre required quest]"}, model(domain.ParseQuest)},
	{"map", []string{"[map name]", "[pathgate pos]", "[virtual movable area]"}, model(domain.ParseMap)},
	{"town", []string{"[area]"}, model(domain.ParseTown)},
	{"shop", []string{"[sell item]", "[one a day item]"}, model(domain.ParseShop)},
	{"gift_box", []string{"[package data]", "[package data selection]", "[package data include usable period]", "[booster info]",
		"[booster select category]", "[random list]"}, parseGiftBox},
	{"cerashop", []string{"[mileage item]", "[package]", "[coin]", "[gift disallowance]", "[max gift count]"}, model(domain.ParseCeraShop)},
	{"skill", []string{"[level info]", "[skill class]", "[skill fitness growtype]"}, parseSkill},
	{"monster_drop", []string{"[common champion drop item]", "[super champion drop item]", "[death tower item]"}, model(domain.ParseMonsterDrop)},
	{"drop_list", nil, model(domain.ParseDropList)},
}

func parseGiftBox(raw []byte, st *pvf.StringTable, sv *pvf.StringView) (any, string, error) {
	box, err := domain.ParseGiftBox(raw, st, sv)
	note := ""
	if err == nil && box.IsEmpty() {
		note = "this item has no gift content; see pvf_item_detail for its other fields"
	}
	return box, note, err
}

func parseSkill(raw []byte, st *pvf.StringTable, sv *pvf.StringView) (any, string, error) {
	s, err := domain.ParseSkill(raw, st, sv)
	s.Modes = slices.DeleteFunc(s.Modes, func(m domain.SkillMode) bool { return m.IsEmpty() })
	return s, "", err
}

func (s *Session) Structured(req StructuredRequest) (*StructuredResult, error) {
	ws, err := s.Workspace()
	if err != nil {
		return nil, err
	}
	p := pvf.NormalizePath(req.Path)
	if !ws.Has(p) {
		return nil, notFound(p, "PVF")
	}
	raw, err := ws.ReadFile(p)
	if err != nil {
		return nil, fmt.Errorf("read %q: %w", p, err)
	}
	if !pvf.IsBinaryScript(raw) && !bytes.HasPrefix(bytes.ToLower(raw[:min(len(raw), 16)]), []byte("#pvf_file")) {
		return nil, fmt.Errorf("%q is not a script; use pvf_read_file", p)
	}
	kind := strings.ToLower(strings.TrimSpace(req.Kind))
	if kind == "" {
		if kind = detectKind(ws, p); kind == "" {
			return nil, fmt.Errorf("%q has no known structure; use pvf_read_file, or force one with kind (%s)", p, kindNames())
		}
	}
	i := slices.IndexFunc(structuredKinds, func(k structuredKind) bool { return k.name == kind })
	if i < 0 {
		return nil, fmt.Errorf("unknown kind %q (expected one of %s)", req.Kind, kindNames())
	}
	data, note, err := structuredKinds[i].parse(raw, ws.StringTable(), ws.StringView())
	if err != nil {
		return nil, fmt.Errorf("parse %q as %s: %w", p, kind, err)
	}
	res := &StructuredResult{Path: p, Kind: kind, Select: strings.Trim(strings.TrimSpace(req.Select), "."), Offset: max(req.Offset, 0), Note: note}
	tree, err := selectTree(newTree(data), res.Select)
	if err != nil {
		return nil, err
	}
	pager := treePager{limit: max(req.Limit, 0), cut: map[string]int{}}
	res.Data, err = encodeTree(pager.page(tree, res.Select, res.Offset))
	res.Truncated = pager.cut
	return res, err
}

func kindNames() string {
	var names []string
	for _, k := range structuredKinds {
		names = append(names, k.name)
	}
	slices.Sort(names)
	return strings.Join(names, ", ")
}

var sectionLine = regexp.MustCompile(`(?m)^\s*(\[[^\]/][^\]\r\n]*\])\s*$`)

func detectKind(ws *workspace.Workspace, p string) string {
	name := path.Base(p)
	switch path.Ext(p) {
	case ".stk":
		return "gift_box"
	case ".shp":
		if strings.HasPrefix(p, "cashshop/") {
			return "cerashop"
		}
		return "shop"
	case ".mob":
		return "monster_drop"
	case ".qst":
		return "quest"
	case ".dgn":
		return "dungeon"
	case ".twn":
		return "town"
	case ".map":
		return "map"
	case ".skl":
		return "skill"
	}
	switch {
	case strings.HasPrefix(p, "etc/independentdrop/"):
		return "drop_list"
	case strings.HasPrefix(p, "etc/independent_drop"):
		return "independent_drop"
	case strings.HasPrefix(p, "etc/worlddrop"):
		return "world_drop"
	case strings.HasPrefix(p, "etc/hellparty"):
		return "hellparty"
	case strings.HasPrefix(name, "cerashop"), strings.HasPrefix(name, "newcashshop"), strings.HasPrefix(name, "mileageshop"):
		return "cerashop"
	case strings.HasPrefix(p, "equipment/"):
		return ""
	}
	text, _, err := ws.ReadText(p)
	if err != nil {
		return ""
	}
	found := map[string]bool{}
	for _, m := range sectionLine.FindAllStringSubmatch(text, -1) {
		found[strings.ToLower(m[1])] = true
	}
	for _, k := range structuredKinds {
		if slices.ContainsFunc(k.sections, func(s string) bool { return found[s] }) {
			return k.name
		}
	}
	return ""
}
