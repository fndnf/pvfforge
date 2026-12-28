package presenter

import (
	"fmt"
	"slices"
	"strings"

	"pvfforge/internal/pvf"
	"pvfforge/internal/slimming"
)

func SlimParsePrefixes(text string) []string {
	var out []string
	for _, f := range strings.FieldsFunc(text, func(r rune) bool { return strings.ContainsRune(",;，；\r\n", r) }) {
		if n := pvf.NormalizePath(f); n != "" && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

func (p *Presenter) SlimAnalyzePVF(keepPrefixes []string) (*slimming.PVFHealthReport, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	ws, err := p.svc.Workspace()
	if err != nil {
		return nil, err
	}
	p.idxMu.Lock()
	idx := p.idx
	p.idxMu.Unlock()
	return slimming.AnalyzePVF(ws, idx, slimming.PVFAnalyzeOptions{ExtraKeepPrefixes: keepPrefixes})
}

func (p *Presenter) SlimApplyPVF(req slimming.PVFSlimRequest) (*slimming.PVFSlimResult, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	ws, err := p.svc.Workspace()
	if err != nil {
		return nil, err
	}
	if req.Note == "" {
		req.Note = "PVF 体检瘦身"
	}
	return slimming.ApplyPVFSlim(ws, req)
}

func SlimLockReason(z slimming.ZombieLstEntry) string {
	switch {
	case z.Locked == "":
		return ""
	case z.LstPath == "n_string.lst":
		return "按位置索引，不能删除"
	}
	return "同编号另有有效文件，不能删除"
}

type SlimRule struct {
	Scope  string
	Reason string
}

var slimRuleNotes = map[string]string{
	"": "根目录文件由引擎按固定文件名加载", ".lst": "编号注册表", ".str": "本地化文本", ".tbl": "引擎数值表", ".dat": "引擎数值表",
	".evt": "活动表", "character/": "基础职业配置", "etc/": "引擎配置表", "cashshop/": "点券商城表", "sqr/": "Squirrel 脚本", "worldmap/": "世界地图",
	"interface/": "界面", "ui/": "界面", "audio/": "音效表", "sound/": "音效表", "clientonly/": "客户端专用表",
	"data/": "引擎数据表", "nexon/": "发行商专用表",
}

func SlimProtectedRules(keepPrefixes []string) []SlimRule {
	var out []SlimRule
	for _, r := range slimming.DefaultPVFProtectedRules() {
		v := SlimRule{Scope: r.Pattern, Reason: slimRuleNotes[r.Pattern]}
		if v.Reason == "" {
			v.Reason = r.Reason
		}
		switch r.Kind {
		case slimming.RuleRoot:
			v.Scope = "根目录下的文件"
		case slimming.RulePrefix:
			v.Scope += "**"
		case slimming.RuleName:
			v.Scope = "*" + v.Scope + "*"
		}
		if len(r.Except) > 0 {
			v.Reason += "（不含 " + strings.Join(r.Except, " ") + "）"
		}
		out = append(out, v)
	}
	for _, k := range keepPrefixes {
		out = append(out, SlimRule{Scope: k + "**", Reason: "自定义保留前缀"})
	}
	return out
}

func (p *Presenter) SlimAnalyzeClient(whitelist string) (*slimming.ClientHealthReport, error) {
	packs, err := p.mediaPacks()
	if err != nil {
		return nil, err
	}
	if whitelist != "" {
		if _, err := slimming.LoadClientWhitelist(whitelist); err != nil {
			return nil, fmt.Errorf("白名单无法使用：%w", err)
		}
	}
	refs, err := p.slimClientRefs()
	if err != nil {
		return nil, err
	}
	return slimming.AnalyzeClient(nil, packs, slimming.ClientAnalyzeOptions{WhitelistPath: whitelist, Refs: refs})
}

func (p *Presenter) slimClientRefs() (*slimming.ClientRefSet, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	ws, err := p.svc.Workspace()
	if err != nil {
		return nil, err
	}
	return slimming.ExtractPVFClientRefs(ws)
}

func (p *Presenter) SlimExportClient(report *slimming.ClientHealthReport, mode slimming.ExportMode, outDir string,
	dryRun bool) (*slimming.ClientExportResult, error) {
	packs, err := p.mediaPacks()
	if err != nil {
		return nil, err
	}
	return slimming.ExportClientSlim(packs, report, slimming.ClientExportRequest{Mode: mode, OutputDir: outDir, DryRun: dryRun})
}
