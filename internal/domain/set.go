package domain

import (
	"fmt"
	"strings"

	"pvfforge/internal/pvf"
)

type SetPiece struct {
	Code           int32  `json:"code,omitempty"`
	Name           string `json:"name"`
	EquipType      string `json:"equip_type,omitempty"`
	EquipTypeLabel string `json:"equip_type_label,omitempty"`
	Path           string `json:"path,omitempty"`
	Current        bool   `json:"current,omitempty"`
}

type SetBonusTier struct {
	PieceCount   int          `json:"piece_count"`
	Stats        []StatField  `json:"stats,omitempty"`
	SkillBonuses []SkillBonus `json:"skill_bonuses,omitempty"`
	Explains     []string     `json:"explains,omitempty"`
}

type SetInfo struct {
	Name         string         `json:"name"`
	Source       string         `json:"source"`
	SourcePath   string         `json:"source_path,omitempty"`
	PartSetIndex int            `json:"part_set_index,omitempty"`
	MasterCode   int32          `json:"master_code,omitempty"`
	Pieces       []SetPiece     `json:"pieces,omitempty"`
	Bonuses      []SetBonusTier `json:"bonuses,omitempty"`
}

type PartSetDef struct {
	Index          int
	PartSetRelPath string
	PartSetPath    string
	Pieces         []SetPiece
}

func ParsePartSetTable(raw []byte, st *pvf.StringTable, sv *pvf.StringView) map[int]*PartSetDef {
	out := make(map[int]*PartSetDef)
	if !pvf.IsBinaryScript(raw) {
		return out
	}
	tokens, err := pvf.DecodeTokens(raw)
	if err != nil {
		return out
	}
	secs := pvf.ParseSections(tokens, st)
	for _, sec := range secs {
		if sec.Name != "[equipment part set]" || len(sec.Values) < 2 {
			continue
		}
		vals := sec.Values
		if vals[0].Type != pvf.TokenInt {
			continue
		}
		idx := int(vals[0].Int32())
		if vals[1].Type != pvf.TokenString {
			continue
		}
		rel, _ := st.Get(int(vals[1].Value))
		relNorm := pvf.NormalizePath(rel)
		fullPath := relNorm
		if !strings.HasPrefix(fullPath, "equipment/") {
			fullPath = pvf.NormalizePath("equipment/" + relNorm)
		}

		def := &PartSetDef{
			Index:          idx,
			PartSetRelPath: relNorm,
			PartSetPath:    fullPath,
		}

		for i := 2; i < len(vals); {
			pieceName, next := resolveTokenStr(vals, i, st, sv)
			if pieceName == "" {
				i++
				continue
			}
			i = next
			if i >= len(vals) || vals[i].Type != pvf.TokenString {
				continue
			}
			eqType, _ := st.Get(int(vals[i].Value))
			i++

			for skip := 0; skip < 2 && i < len(vals) && (vals[i].Type == pvf.TokenInt || vals[i].Type == pvf.TokenIntEx); skip++ {
				i++
			}
			def.Pieces = append(def.Pieces, SetPiece{
				Name:           cleanInlineNewlines(pieceName),
				EquipType:      eqType,
				EquipTypeLabel: TranslateEquipType(eqType),
			})
		}
		if _, exists := out[idx]; !exists {
			out[idx] = def
		}
	}
	return out
}

func ParseSetData(raw []byte, st *pvf.StringTable, sv *pvf.StringView) (setName string, setItemCodes []int32, bonuses []SetBonusTier) {
	if !pvf.IsBinaryScript(raw) {
		return "", nil, nil
	}
	tokens, err := pvf.DecodeTokens(raw)
	if err != nil {
		return "", nil, nil
	}
	return parseSetTokens(tokens, st, sv)
}

func parseSetTokens(tokens []pvf.Token, st *pvf.StringTable, sv *pvf.StringView) (setName string, setItemCodes []int32, bonuses []SetBonusTier) {
	secs := pvf.ParseSections(tokens, st)
	var fullExplains []string
	for _, sec := range secs {
		switch sec.Name {
		case "[set name]":
			if s := cleanInlineNewlines(pvf.SectionString(sec, st, sv)); s != "" {
				setName = s
			}
		case "[set item]":
			for _, code := range pvf.SectionInts(sec) {
				if code > 0 {
					setItemCodes = append(setItemCodes, code)
				}
			}
		case "[fullset basic explain]", "[fullset detail explain]":
			if s := strings.TrimSpace(strings.ReplaceAll(pvf.SectionString(sec, st, sv), "\\n", "\n")); s != "" {
				fullExplains = append(fullExplains, s)
			}
		case "[set ability]":
			tier := parseBonusBlock(0, sec.Values, st, sv)
			if len(tier.Stats) > 0 || len(tier.SkillBonuses) > 0 || len(tier.Explains) > 0 {
				bonuses = append(bonuses, tier)
			}
		case "[piece set ability]":
			if len(sec.Values) == 0 {
				continue
			}
			pieceCount := 0
			start := 0
			if sec.Values[0].Type == pvf.TokenInt {
				pieceCount = int(sec.Values[0].Int32())
				start = 1
			}
			tier := parseBonusBlock(pieceCount, sec.Values[start:], st, sv)
			if len(tier.Stats) > 0 || len(tier.SkillBonuses) > 0 || len(tier.Explains) > 0 {
				bonuses = append(bonuses, tier)
			}
		}
	}

	if len(fullExplains) > 0 {
		attached := false
		for i := range bonuses {
			if bonuses[i].PieceCount == 0 {
				bonuses[i].Explains = append(bonuses[i].Explains, fullExplains...)
				attached = true
				break
			}
		}
		if !attached {
			bonuses = append(bonuses, SetBonusTier{PieceCount: 0, Explains: fullExplains})
		}
	}
	return setName, setItemCodes, bonuses
}

func parseBonusBlock(pieceCount int, vals []pvf.Token, st *pvf.StringTable, sv *pvf.StringView) SetBonusTier {
	tier := SetBonusTier{PieceCount: pieceCount}
	specBySection := make(map[string]statSpec, len(knownStatSpecs))
	for _, sp := range knownStatSpecs {
		specBySection[sp.section] = sp
	}

	subSecs := pvf.ParseSections(vals, st)
	for _, sub := range subSecs {
		switch sub.Name {
		case "[parameter basic explain]", "[basic explain]", "[detail explain]", "[fullset basic explain]", "[fullset detail explain]":
			if s := strings.TrimSpace(strings.ReplaceAll(pvf.SectionString(sub, st, sv), "\\n", "\n")); s != "" {
				tier.Explains = append(tier.Explains, s)
			}
		case "[skill levelup]":
			svs := sub.Values
			for i := 0; i+2 < len(svs); {
				if svs[i].Type == pvf.TokenString && svs[i+1].Type == pvf.TokenInt && svs[i+2].Type == pvf.TokenInt {
					job, _ := st.Get(int(svs[i].Value))
					tier.SkillBonuses = append(tier.SkillBonuses, SkillBonus{
						Job:     job,
						SkillID: int(svs[i+1].Int32()),
						Delta:   int(svs[i+2].Int32()),
					})
					i += 3
				} else {
					i++
				}
			}
		case "[all skill item]":

			svs := sub.Values
			for i := 0; i+3 < len(svs); {
				if svs[i].Type == pvf.TokenString && svs[i+1].Type == pvf.TokenInt && svs[i+2].Type == pvf.TokenInt && svs[i+3].Type == pvf.TokenInt {
					job, _ := st.Get(int(svs[i].Value))
					tier.Explains = append(tier.Explains, fmt.Sprintf("%s Lv.%d~%d 全部技能 +%d", strings.Trim(job, "[]"), svs[i+1].Int32(), svs[i+2].Int32(), svs[i+3].Int32()))
					i += 4
				} else {
					i++
				}
			}
		default:
			if sp, ok := specBySection[sub.Name]; ok {
				if sf, ok := buildStatField(sp, sub); ok {
					tier.Stats = append(tier.Stats, sf)
				}
			}
		}
	}
	return tier
}

func resolveTokenStr(tokens []pvf.Token, idx int, st *pvf.StringTable, sv *pvf.StringView) (string, int) {
	if idx >= len(tokens) {
		return "", idx
	}
	tok := tokens[idx]
	switch tok.Type {
	case pvf.TokenString:
		s, _ := st.Get(int(tok.Value))
		return s, idx + 1
	case pvf.TokenStringLinkIndex:
		if idx+1 < len(tokens) && tokens[idx+1].Type == pvf.TokenStringLink {
			key, _ := st.Get(int(tokens[idx+1].Value))
			if v, ok := sv.Lookup(int(tok.Int32()), key); ok {
				return v, idx + 2
			}
			return key, idx + 2
		}
	}
	return "", idx
}
