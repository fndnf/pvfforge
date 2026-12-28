package domain

import (
	"fmt"
	"path"
	"strconv"
	"strings"

	"pvfforge/internal/pvf"
)

type CreatureInfo struct {
	StartLevel          int              `json:"start_level,omitempty"`
	PermissionLevel     int              `json:"permission_level,omitempty"`
	MaxLevel            int              `json:"max_level,omitempty"`
	ParentMaxLevel      int              `json:"parent_max_level,omitempty"`
	LearnOverSkillLevel int              `json:"learn_overskill_level,omitempty"`
	Layer               string           `json:"layer,omitempty"`
	Width               []int            `json:"width,omitempty"`
	FloatingHeight      int              `json:"floating_height,omitempty"`
	Gravity             int              `json:"gravity,omitempty"`
	MoveSpeed           []int            `json:"move_speed,omitempty"`
	ArtifactSlots       []string         `json:"artifact_slots,omitempty"`
	SkillRecoveryTime   int              `json:"skill_recovery_time,omitempty"`
	OverSkillRecovery   int              `json:"over_skill_recovery_time,omitempty"`
	SkillMP             int              `json:"skill_mp,omitempty"`
	OverSkillMP         int              `json:"over_skill_mp,omitempty"`
	EvolutionQuest      int32            `json:"evolution_quest,omitempty"`
	EvolutionCreatureID int32            `json:"evolution_creature_id,omitempty"`
	EvolutionName       string           `json:"evolution_name,omitempty"`
	EvolutionPath       string           `json:"evolution_path,omitempty"`
	Motions             []CreatureMotion `json:"motions,omitempty"`
	Skills              []CreatureSkill  `json:"skills,omitempty"`
	LinkedItems         []CreatureLink   `json:"linked_items,omitempty"`
}

type CreatureMotion struct {
	Kind    string `json:"kind"`
	Section string `json:"section,omitempty"`
	RelPath string `json:"rel_path"`
	Path    string `json:"path,omitempty"`
}

type CreatureSkill struct {
	Type         string `json:"type,omitempty"`
	RawType      string `json:"raw_type,omitempty"`
	Name         string `json:"name,omitempty"`
	Explain      string `json:"explain,omitempty"`
	RecoveryTime int    `json:"recovery_time,omitempty"`
	LearnLevel   int    `json:"learn_level,omitempty"`
	MP           int    `json:"mp,omitempty"`
	MotionRel    string `json:"motion_rel,omitempty"`
	MotionPath   string `json:"motion_path,omitempty"`
	SkillInfoRel string `json:"skill_info_rel,omitempty"`
	SkillInfo    string `json:"skill_info,omitempty"`
	AttackRel    string `json:"attack_rel,omitempty"`
	AttackInfo   string `json:"attack_info,omitempty"`
}

type CreatureLink struct {
	Code      int32  `json:"code"`
	Name      string `json:"name"`
	Path      string `json:"path"`
	Rarity    int    `json:"rarity"`
	IconPath  string `json:"icon_path,omitempty"`
	IconIndex int    `json:"icon_index,omitempty"`
	IsEgg     bool   `json:"is_egg,omitempty"`
}

func parseCreatureInfo(basePath string, secs []pvf.Section, st *pvf.StringTable, sv *pvf.StringView) *CreatureInfo {
	cre := &CreatureInfo{}
	addMotion := func(kind, section, rel string) {
		rel = strings.TrimSpace(rel)
		if rel == "" {
			return
		}
		cre.Motions = append(cre.Motions, CreatureMotion{
			Kind:    kind,
			Section: section,
			RelPath: rel,
			Path:    resolveCreatureRelPath(basePath, rel),
		})
	}

	var legacySkillStrings []string
	var legacySkillMotion, legacyOverMotion string
	var legacySkillInfo string
	var legacyAttackInfos []string
	var hasSkillList bool

	for _, sec := range secs {
		switch sec.Name {
		case "[start level]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 {
				cre.StartLevel = int(ints[0])
			}
		case "[permission level]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 {
				cre.PermissionLevel = int(ints[0])
			}
		case "[max level]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 {
				cre.MaxLevel = int(ints[0])
			}
		case "[parent max level]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 {
				cre.ParentMaxLevel = int(ints[0])
			}
		case "[learn overskill level]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 {
				cre.LearnOverSkillLevel = int(ints[0])
			}
		case "[layer]":
			cre.Layer = strings.Trim(strings.TrimSpace(pvf.SectionString(sec, st, sv)), "[]")
		case "[width]":
			for _, n := range pvf.SectionInts(sec) {
				cre.Width = append(cre.Width, int(n))
			}
		case "[floating height]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 {
				cre.FloatingHeight = int(ints[0])
			}
		case "[gravity]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 {
				cre.Gravity = int(ints[0])
			}
		case "[move speed]":
			for _, n := range pvf.SectionInts(sec) {
				cre.MoveSpeed = append(cre.MoveSpeed, int(n))
			}
		case "[artifact slot]":
			for _, slot := range pvf.SectionStrings(sec, st, sv) {
				if lbl := translateArtifactSlot(slot); lbl != "" {
					cre.ArtifactSlots = append(cre.ArtifactSlots, lbl)
				}
			}
		case "[skill recovery time]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 {
				cre.SkillRecoveryTime = int(ints[0])
			}
		case "[over skill recovery time]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 {
				cre.OverSkillRecovery = int(ints[0])
			}
		case "[skill MP]", "[skill mp]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 {
				cre.SkillMP = int(ints[0])
			}
		case "[over skill MP]", "[over skill mp]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 {
				cre.OverSkillMP = int(ints[0])
			}
		case "[evolution quest]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 && ints[0] > 0 {
				cre.EvolutionQuest = ints[0]
			}
		case "[evolution creature id]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 && ints[0] > 0 {
				cre.EvolutionCreatureID = ints[0]
			}
		case "[basic motion]":
			addMotion("待机", sec.Name, pvf.SectionString(sec, st, sv))
		case "[walk motion]":
			addMotion("行走", sec.Name, pvf.SectionString(sec, st, sv))
		case "[run motion]":
			addMotion("奔跑", sec.Name, pvf.SectionString(sec, st, sv))
		case "[response motion]":
			addMotion("响应", sec.Name, pvf.SectionString(sec, st, sv))
		case "[equip motion]":
			addMotion("穿戴", sec.Name, pvf.SectionString(sec, st, sv))
		case "[skill motion]":
			rel := pvf.SectionString(sec, st, sv)
			legacySkillMotion = rel
			addMotion("技能", sec.Name, rel)
		case "[over skill motion]":
			rel := pvf.SectionString(sec, st, sv)
			legacyOverMotion = rel
			addMotion("终结技能", sec.Name, rel)
		case "[special motion]":
			addMotion("特殊动作", sec.Name, pvf.SectionString(sec, st, sv))
		case "[random motion]":
			rels := pvf.SectionStrings(sec, st, sv)
			for i, rel := range rels {
				kind := "随机动作"
				if len(rels) > 1 {
					kind = fmt.Sprintf("随机动作 %d", i+1)
				}
				addMotion(kind, sec.Name, rel)
			}
		case "[skill string]":
			legacySkillStrings = pvf.SectionStrings(sec, st, sv)
		case "[skill info]":
			legacySkillInfo = strings.TrimSpace(pvf.SectionString(sec, st, sv))
		case "[attack info]":
			legacyAttackInfos = pvf.SectionStrings(sec, st, sv)
		case "[skill list]":
			hasSkillList = true
			for _, node := range pvf.ParseSections(sec.Values, st) {
				if node.Name != "[skill node]" {
					continue
				}
				sk := parseCreatureSkillNode(basePath, node.Values, st, sv, cre)
				cre.Skills = append(cre.Skills, sk)
				if sk.MotionRel != "" {
					kind := "技能"
					if strings.EqualFold(sk.RawType, "over skill") {
						kind = "终结技能"
					}
					if !hasMotionPath(cre.Motions, sk.MotionPath) {
						addMotion(kind, "[skill motion]", sk.MotionRel)
					}
				}
			}
		}
	}

	if !hasSkillList && len(legacySkillStrings) > 0 {
		for idx := 0; idx < len(legacySkillStrings); idx += 2 {
			name := strings.TrimSpace(legacySkillStrings[idx])
			explain := ""
			if idx+1 < len(legacySkillStrings) {
				explain = strings.TrimSpace(strings.ReplaceAll(legacySkillStrings[idx+1], "\\n", "\n"))
			}
			if name == "" && explain == "" {
				continue
			}
			isOver := idx >= 2
			sk := CreatureSkill{
				Type:    "普通技能",
				RawType: "general skill",
				Name:    name,
				Explain: explain,
			}
			if isOver {
				sk.Type = "终结技能"
				sk.RawType = "over skill"
				sk.RecoveryTime = cre.OverSkillRecovery
				sk.MP = cre.OverSkillMP
				sk.LearnLevel = cre.LearnOverSkillLevel
				if legacyOverMotion != "" {
					sk.MotionRel = legacyOverMotion
					sk.MotionPath = resolveCreatureRelPath(basePath, legacyOverMotion)
				}
			} else {
				sk.RecoveryTime = cre.SkillRecoveryTime
				sk.MP = cre.SkillMP
				if legacySkillMotion != "" {
					sk.MotionRel = legacySkillMotion
					sk.MotionPath = resolveCreatureRelPath(basePath, legacySkillMotion)
				}
				if legacySkillInfo != "" {
					sk.SkillInfoRel = legacySkillInfo
					sk.SkillInfo = resolveCreatureRelPath(basePath, legacySkillInfo)
				}
			}
			atkIdx := idx / 2
			if atkIdx < len(legacyAttackInfos) && strings.TrimSpace(legacyAttackInfos[atkIdx]) != "" {
				sk.AttackRel = strings.TrimSpace(legacyAttackInfos[atkIdx])
				sk.AttackInfo = resolveCreatureRelPath(basePath, sk.AttackRel)
			}
			cre.Skills = append(cre.Skills, sk)
		}
	}

	return cre
}

func parseCreatureSkillNode(basePath string, tokens []pvf.Token, st *pvf.StringTable, sv *pvf.StringView, cre *CreatureInfo) CreatureSkill {
	var sk CreatureSkill
	for _, sec := range pvf.ParseSections(tokens, st) {
		switch sec.Name {
		case "[skill type]":
			sk.RawType = strings.TrimSpace(pvf.SectionString(sec, st, sv))
			sk.Type = translateCreatureSkillType(sk.RawType)
		case "[skill name]":
			sk.Name = strings.TrimSpace(pvf.SectionString(sec, st, sv))
		case "[skill explain]":
			sk.Explain = strings.TrimSpace(strings.ReplaceAll(pvf.SectionString(sec, st, sv), "\\n", "\n"))
		case "[skill recovery time]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 {
				sk.RecoveryTime = int(ints[0])
			}
		case "[learn skill level]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 {
				sk.LearnLevel = int(ints[0])
			}
		case "[skill mp]", "[skill MP]":
			if ints := pvf.SectionInts(sec); len(ints) > 0 {
				sk.MP = int(ints[0])
			}
		case "[skill motion]":
			if rel := strings.TrimSpace(pvf.SectionString(sec, st, sv)); rel != "" {
				sk.MotionRel = rel
				sk.MotionPath = resolveCreatureRelPath(basePath, rel)
			}
		case "[skill info]":
			if rel := strings.TrimSpace(pvf.SectionString(sec, st, sv)); rel != "" {
				sk.SkillInfoRel = rel
				sk.SkillInfo = resolveCreatureRelPath(basePath, rel)
			}
		case "[attack info]":
			if rel := strings.TrimSpace(pvf.SectionString(sec, st, sv)); rel != "" {
				sk.AttackRel = rel
				sk.AttackInfo = resolveCreatureRelPath(basePath, rel)
			}
		}
	}
	if sk.RecoveryTime == 0 {
		if strings.EqualFold(sk.RawType, "over skill") && cre.OverSkillRecovery > 0 {
			sk.RecoveryTime = cre.OverSkillRecovery
		} else if cre.SkillRecoveryTime > 0 {
			sk.RecoveryTime = cre.SkillRecoveryTime
		}
	}
	return sk
}

func translateCreatureSkillType(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "general skill":
		return "普通技能"
	case "over skill":
		return "终结技能"
	default:
		return strings.TrimSpace(raw)
	}
}

func translateArtifactSlot(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "red":
		return "红"
	case "blue":
		return "蓝"
	case "green":
		return "绿"
	default:
		return strings.TrimSpace(raw)
	}
}

func resolveCreatureRelPath(baseFile, rel string) string {
	rel = strings.TrimSpace(rel)
	if rel == "" {
		return ""
	}
	rel = strings.ReplaceAll(rel, `\`, "/")
	if strings.HasPrefix(rel, "/") {
		return pvf.NormalizePath(strings.TrimPrefix(rel, "/"))
	}
	dir := path.Dir(pvf.NormalizePath(baseFile))
	if dir == "." || dir == "" {
		return pvf.NormalizePath(rel)
	}
	return pvf.NormalizePath(path.Clean(dir + "/" + rel))
}

func hasMotionPath(motions []CreatureMotion, p string) bool {
	for _, m := range motions {
		if m.Path == p {
			return true
		}
	}
	return false
}

func FormatIntList(vals []int, sep string) string {
	parts := make([]string, len(vals))
	for i, v := range vals {
		parts[i] = strconv.Itoa(v)
	}
	return strings.Join(parts, sep)
}

func FormatCreatureCooldown(ms int) string {
	if ms <= 0 {
		return ""
	}
	if ms%1000 == 0 {
		return fmt.Sprintf("%d秒", ms/1000)
	}
	return fmt.Sprintf("%.1f秒", float64(ms)/1000.0)
}
