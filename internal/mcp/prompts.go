package mcp

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"pvfforge/internal/mcp/ops"
)

type promptArg struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Required    bool   `json:"required,omitempty"`
}

type promptDef struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Arguments   []promptArg `json:"arguments,omitempty"`
}

var prompts = []promptDef{
	{
		Name:        "edit_item",
		Description: "Safely inspect and modify a DNF equipment, stackable, skill, quest, or effect without breaking shared assets or duplicate sections.",
		Arguments: []promptArg{
			{Name: "item", Description: "Target item name, code, or virtual path.", Required: true},
			{Name: "task", Description: "Task area: equipment, effects, set, skill, quest, shop, giftbox, drop, new_item, or nut."},
		},
	},
	{
		Name:        "port_item",
		Description: "Compare and port an item from the mounted reference PVF with code-collision checks and dependency review.",
		Arguments: []promptArg{
			{Name: "item", Description: "Reference item name, code, or virtual path.", Required: true},
		},
	},
	{
		Name:        "debug_pvf",
		Description: "Diagnose why a PVF edit did not take effect or caused a client/server error.",
		Arguments: []promptArg{
			{Name: "symptom", Description: "Observed symptom or error message.", Required: true},
		},
	},
}

func (s *Server) getPrompt(params json.RawMessage) (any, error) {
	var p struct {
		Name      string            `json:"name"`
		Arguments map[string]string `json:"arguments"`
	}
	if err := json.Unmarshal(params, &p); err != nil || strings.TrimSpace(p.Name) == "" {
		return nil, &rpcError{codeInvalidParams, "prompts/get needs params with name"}
	}
	i := slices.IndexFunc(prompts, func(d promptDef) bool { return d.Name == p.Name })
	if i < 0 {
		return nil, &rpcError{codeInvalidParams, fmt.Sprintf("unknown prompt: %q", p.Name)}
	}

	var text string
	switch p.Name {
	case "edit_item":
		item := strings.TrimSpace(p.Arguments["item"])
		task := strings.TrimSpace(p.Arguments["task"])
		if task == "" {
			task = "equipment"
		}
		guideText := ""
		if g, err := s.ses.Guide(ops.GuideRequest{Task: task}); err == nil && g.Content != "" {
			guideText = "\n\n---\n" + g.Content
		}
		text = fmt.Sprintf("Modify PVF target %q safely:\n1. Call pvf_trace(%q) to inspect linked .apd/.obj/.act/.atk assets, incoming references, duplicate sections, and sibling variants (*ex.skl, (r) shops, same-basename upgrades).\n2. Read the target and at least one real sample with pvf_read_file.\n3. If an effect lives in a shared asset (refs >= 2), use pvf_fork_asset instead of editing in place.\n4. Use pvf_stage_patch_fields (with duplicates:\"collapse\" for repeated scalar tags) and sync [basic explain] (escape %% as %%%%)\n5. Finish with pvf_diff and pvf_validate.%s", item, item, guideText)
	case "port_item":
		item := strings.TrimSpace(p.Arguments["item"])
		text = fmt.Sprintf("Port reference item %q into the primary PVF:\n1. Locate the item with pvf_search(source=\"ref\", query=%q) and inspect it with pvf_read_file(source=\"ref\").\n2. Check free codes across equipment/stackable with pvf_lookup_codes.\n3. Run pvf_ref_port(item=%q, dry_run=true) first and inspect file collisions, code conflicts, and missing client images.\n4. Stage with pvf_ref_port, then verify with pvf_diff and pvf_validate.", item, item, item)
	case "debug_pvf":
		symptom := strings.TrimSpace(p.Arguments["symptom"])
		text = fmt.Sprintf("Diagnose PVF issue: %q\n1. Call pvf_status and pvf_validate to inspect recent staged operations and structural errors.\n2. Call pvf_trace on the suspect item/file to check: (a) duplicate last-wins sections ([need material]/[price]), (b) effects living in downstream .apd/.obj, (c) unsynced *ex.skl / dual-gender [at *] / (r) shop / upgraded set copies.\n3. Check local knowledge base with kb_search for known root causes.\n4. Report observed PVF facts separately from KB hypotheses before staging any fix.", symptom)
	}

	return map[string]any{
		"description": prompts[i].Description,
		"messages": []any{
			map[string]any{
				"role":    "user",
				"content": map[string]any{"type": "text", "text": text},
			},
		},
	}, nil
}
