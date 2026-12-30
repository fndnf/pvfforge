package cli

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"pvfforge/internal/domain"
	"pvfforge/internal/index"
	"pvfforge/internal/mcp/ops"
	"pvfforge/internal/pvf"
	"pvfforge/internal/workspace"
)

func field(w io.Writer, label, format string, args ...any) {
	if s := fmt.Sprintf(format, args...); s != "" {
		fmt.Fprintf(w, "%-14s %s\n", label, s)
	}
}

func more(w io.Writer, shown, total int) {
	if shown < total {
		fmt.Fprintf(w, "... %d of %d shown\n", shown, total)
	}
}

func oneLine(s string, limit int) string {
	r := []rune(strings.Join(strings.Fields(strings.ToValidUTF8(s, "\ufffd")), " "))
	if len(r) > limit {
		return string(r[:limit]) + "..."
	}
	return string(r)
}

func block(w io.Writer, title string, lines []string) {
	if len(lines) == 0 {
		return
	}
	fmt.Fprintf(w, "%s (%d):\n", title, len(lines))
	for _, l := range lines {
		fmt.Fprintf(w, "  %s\n", l)
	}
}

func printInfo(w io.Writer, i *ops.InfoResult) {
	if i.FileCount > 0 {
		field(w, "PVF", "%s", i.PVFPath)
		field(w, "Encoding", "%s", i.Encoding)
		if i.Format == pvf.FormatNewNkpi {
			field(w, "Format", "NKPI (experimental: edit and add scripts, save as a new file only)")
		}
		field(w, "Files", "%d", i.FileCount)
		field(w, "Strings", "%d (%d .str files)", i.StringCount, i.StrViewFiles)
		field(w, "Reference", "%s", i.RefPVFPath)
		field(w, "Session", "%s", i.SessionDir)
		if i.StagingClean {
			field(w, "Staging", "clean")
		} else {
			field(w, "Staging", "%d staged files", i.StagedFiles)
		}
	}
	if i.KBLoaded {
		if i.KBEmbedded {
			field(w, "Knowledge base", "built-in (embedded)")
		} else {
			field(w, "Knowledge base", "%s", i.KBDir)
		}
	}
	if i.ClientLoaded {
		field(w, "Client", "%s (%d NPK, %d IMG)", i.ClientDir, i.NPKCount, i.IMGCount)
	}
	if len(i.Categories) > 0 {
		fmt.Fprintln(w, "\nCategories:")
		cats := make([]domain.Category, 0, len(i.Categories))
		for c := range i.Categories {
			cats = append(cats, c)
		}
		slices.Sort(cats)
		for _, c := range cats {
			fmt.Fprintf(w, "  %8d  %s (%s)\n", i.Categories[c], c, domain.CategoryLabel(c))
		}
	}
	if len(i.Registries) > 0 {
		fmt.Fprintln(w, "\nRegistries:")
		for _, r := range i.Registries {
			fmt.Fprintf(w, "  %8d  %-24s %s\n", r.Count, r.Key, r.LstPath)
		}
	}
	for _, s := range i.Warnings {
		fmt.Fprintf(w, "warning: %s\n", s)
	}
}

func printList(w io.Writer, r *ops.ListResult) {
	for _, p := range r.Paths {
		fmt.Fprintln(w, p)
	}
	more(w, len(r.Paths), r.Total)
}

func printText(w io.Writer, r *ops.ReadResult) {
	_, _ = io.WriteString(w, r.Text)
	if r.Text != "" && !strings.HasSuffix(r.Text, "\n") {
		fmt.Fprintln(w)
	}
}

func printItem(w io.Writer, it *ops.ItemResult) {
	s := it.Summary
	name := s.Name
	if s.Name2 != "" {
		name += " / " + s.Name2
	}
	number := func(label string, n int) {
		if n != 0 {
			field(w, label, "%d", n)
		}
	}
	field(w, "Name", "%s", name)
	number("Code", int(s.Code))
	field(w, "Path", "%s", s.Path)
	field(w, "Registry", "%s", s.Registry)
	if it.RarityName != "" {
		field(w, "Rarity", "%d %s", s.Rarity, it.RarityName)
	}
	number("Level", s.MinLevel)
	number("Grade", s.Grade)
	field(w, "Type", "%s", strings.TrimSpace(s.EquipType+" "+s.StackableType))
	field(w, "Armor", "%s", it.ArmorType)
	field(w, "Jobs", "%s", strings.Join(it.UsableJobs, " "))
	field(w, "Trade", "%s", it.AttachType)
	number("Price", it.Price)
	number("Repair price", it.RepairPrice)
	number("Value", it.Value)
	number("Weight", it.Weight)
	number("Durability", it.Durability)
	number("Cooldown", it.CoolTime)
	if s.IconPath != "" {
		field(w, "Icon", "%s frame %d", s.IconPath, s.IconIndex)
	}
	if it.SetName != "" {
		field(w, "Set", "%s (part %d)", it.SetName, it.SetPartIndex)
	}
	var lines []string
	for _, f := range append(slices.Clone(it.BaseStats), it.ExtraStats...) {
		lines = append(lines, fmt.Sprintf("%s: %s", f.Label, f.Value))
	}
	block(w, "Stats", lines)
	lines = nil
	for _, b := range it.SkillBonuses {
		l := fmt.Sprintf("%s skill %d %+d", b.Job, b.SkillID, b.Delta)
		if b.Label != "" {
			l += " (" + b.Label + ")"
		}
		lines = append(lines, l)
	}
	block(w, "Skill bonuses", lines)
	lines = nil
	for _, p := range it.PackageItems {
		lines = append(lines, fmt.Sprintf("%d x%d %s", p.ItemCode, p.Count, p.Name))
	}
	block(w, "Contains", lines)
	for _, t := range []struct{ title, text string }{
		{"Basic explain", it.BasicExplain}, {"Detail explain", it.DetailExplain}, {"Flavor text", it.FlavorText},
	} {
		if t.text != "" {
			fmt.Fprintf(w, "%s:\n  %s\n", t.title, strings.ReplaceAll(strings.ReplaceAll(t.text, "\r\n", "\n"), "\n", "\n  "))
		}
	}
	if cre := it.Creature; cre != nil {
		if cre.StartLevel > 0 || cre.MaxLevel > 0 {
			field(w, "Creature Lv", "%d ~ %d", cre.StartLevel, cre.MaxLevel)
		}
		if len(cre.ArtifactSlots) > 0 {
			field(w, "Artifacts", "%s", strings.Join(cre.ArtifactSlots, " / "))
		}
		var slines []string
		for _, sk := range cre.Skills {
			s := sk.Name
			if sk.Type != "" {
				s = "[" + sk.Type + "] " + s
			}
			if sk.Explain != "" {
				s += ": " + oneLine(sk.Explain, 120)
			}
			slines = append(slines, s)
		}
		block(w, "Creature skills", slines)
		var mlines []string
		for _, m := range cre.Motions {
			mlines = append(mlines, fmt.Sprintf("%s: %s", m.Kind, m.RelPath))
		}
		block(w, "Creature motions", mlines)
	}
	field(w, "Sections", "%s", strings.Join(it.SectionNames, " "))
	lines = nil
	for _, o := range it.OtherMatches {
		lines = append(lines, summaryLine(o))
	}
	block(w, "Same code elsewhere", lines)
}

func summaryLine(it domain.ItemSummary) string {
	return fmt.Sprintf("%10d  %-12s lv%-3d r%d  %s  %s", it.Code, it.Registry, it.MinLevel, it.Rarity, it.Path, it.Name)
}

func printSearch(w io.Writer, r *index.SearchResult) {
	for _, it := range r.Items {
		fmt.Fprintln(w, summaryLine(it))
	}
	fmt.Fprintf(w, "%d of %d matches\n", len(r.Items), r.Total)
}

func printRefs(w io.Writer, r *ops.RefsResult) {
	for _, it := range r.TargetItems {
		fmt.Fprintf(w, "target: %s\n", strings.TrimSpace(summaryLine(it)))
	}
	for _, h := range r.Hits {
		fmt.Fprintf(w, "%s", h.SourcePath)
		if h.SourceName != "" {
			fmt.Fprintf(w, " (%s)", oneLine(h.SourceName, 40))
		}
		fmt.Fprintf(w, "  %s: %s\n", strings.TrimSpace(h.MatchKind+" "+h.Section), oneLine(h.Snippet, 100))
	}
	fmt.Fprintf(w, "%d files", len(r.Hits))
	if r.Truncated {
		fmt.Fprint(w, "; there are more, raise --limit")
	}
	fmt.Fprintln(w)
}

func printDeps(w io.Writer, g *index.DependencyGraph) {
	fmt.Fprintln(w, g.RootPath)
	block(w, "PVF files", g.PVFFiles)
	block(w, "Client images", g.ClientImages)
	block(w, "Client sounds", g.ClientSounds)
	block(w, "Missing", g.MissingFiles)
	block(w, "Registered", g.RegistryNotes)
}

func printRefDiff(w io.Writer, s *index.ArchiveDiffSummary) {
	for _, e := range s.Entries {
		fmt.Fprintf(w, "%-16s %s (%d -> %d bytes)\n", e.Status, e.Path, e.PrimarySize, e.RefSize)
	}
	more(w, len(s.Entries), s.OnlyInPrimary+s.AddedInRef+s.Modified)
	fmt.Fprintf(w, "%d only in primary, %d only in reference, %d modified, %d unchanged\n", s.OnlyInPrimary, s.AddedInRef, s.Modified, s.Unchanged)
}

func printPortPlan(w io.Writer, p *index.PortPlan) {
	field(w, "Target", "%s", p.TargetPath)
	if p.TargetItem != nil {
		field(w, "Item", "%s", strings.TrimSpace(summaryLine(*p.TargetItem)))
	}
	if p.RegistryLstPath != "" {
		field(w, "Register in", "%s as %d", p.RegistryLstPath, p.SuggestedCode)
	}
	block(w, "Files to copy", p.FilesToCopy)
	block(w, "Already present", p.ExistingFiles)
	block(w, "Code conflicts", p.CodeConflicts)
	block(w, "Missing in reference", p.Dependencies.MissingFiles)
	block(w, "Client images", p.Dependencies.ClientImages)
	block(w, "Client sounds", p.Dependencies.ClientSounds)
}

func outcome(dryRun bool, opID string) string {
	switch {
	case dryRun:
		return "dry run, nothing staged"
	case opID == "":
		return "no change"
	}
	return "staged as " + opID
}

func printPort(w io.Writer, r *workspace.PortResult) {
	field(w, "Target", "%s", r.TargetPath)
	if r.LstPath != "" {
		field(w, "Registered", "%d in %s", r.Code, r.LstPath)
		if r.CodeRemapped {
			field(w, "", "(reference code %d)", r.RefCode)
		}
	}
	block(w, "Copied", r.Copied)
	block(w, "Kept existing", r.Existing)
	block(w, "Missing", r.Missing)
	block(w, "Client images", r.ClientImages)
	block(w, "Client sounds", r.ClientSounds)
	printWarnings(w, r.Warnings)
	if r.DryRun {
		printDiffs(w, r.Diffs)
	}
	fmt.Fprintln(w, outcome(r.DryRun, r.OpID))
}

func printWarnings(w io.Writer, warnings []string) {
	for _, s := range warnings {
		fmt.Fprintf(w, "warning: %s\n", s)
	}
}

func printStage(w io.Writer, r *ops.StageResult) {
	if r.Diff != nil {
		printDiffs(w, []workspace.FileDiff{*r.Diff})
	}
	fmt.Fprintf(w, "%s: %s (%d staged files)\n", r.Path, outcome(false, r.OpID), r.StagedFiles)
}

func printCreated(w io.Writer, r *workspace.CreateItemResult) {
	printWarnings(w, r.Warnings)
	if r.DryRun {
		printDiffs(w, r.Diffs)
	}
	fmt.Fprintf(w, "%d %s in %s: %s\n", r.Code, r.Path, r.LstPath, outcome(r.DryRun, r.OpID))
}

func printBatch(w io.Writer, r *ops.BatchResult) {
	if r.DryRun {
		printDiffs(w, r.Diffs)
		if r.DiffsOmitted > 0 {
			fmt.Fprintf(w, "... %d more diffs, raise --max-diffs\n", r.DiffsOmitted)
		}
	} else {
		block(w, "Changed", r.Changed)
	}
	var skipped []string
	for _, s := range r.Skipped {
		skipped = append(skipped, s.Path+": "+s.Reason)
	}
	block(w, "Skipped", skipped)
	fmt.Fprintf(w, "%d selected, %d changed, %d skipped: %s\n", r.Matched, r.ChangedCount, r.SkippedCount, outcome(r.DryRun, r.OpID))
}

func printStatus(w io.Writer, s *workspace.WorkspaceStatus) {
	field(w, "PVF", "%s", s.BasePath)
	field(w, "Reference", "%s", s.RefPath)
	field(w, "Session", "%s", s.SessionDir)
	for _, f := range s.Files {
		fmt.Fprintf(w, "  %-9s %s (%d -> %d bytes)\n", f.Status, f.Path, f.BaseSize, f.Size)
	}
	if s.Clean {
		fmt.Fprintln(w, "clean: nothing is staged")
		return
	}
	fmt.Fprintf(w, "%d added, %d modified, %d deleted, %d new strings, %d operations\n", s.Added, s.Modified, s.Deleted, s.StringsAdded, s.Operations)
}

func printDiffs(w io.Writer, diffs []workspace.FileDiff) {
	if len(diffs) == 0 {
		fmt.Fprintln(w, "no differences")
	}
	for _, d := range diffs {
		if d.Unified != "" {
			fmt.Fprintln(w, strings.TrimSuffix(d.Unified, "\n"))
		} else {
			fmt.Fprintf(w, "%s %s (%d -> %d bytes)\n", d.Status, d.Path, d.OldSize, d.NewSize)
		}
		if d.EOL != "" {
			fmt.Fprintf(w, "# line endings: %s\n", d.EOL)
		}
		if d.Note != "" {
			fmt.Fprintf(w, "# %s\n", d.Note)
		}
		for _, c := range d.Codes {
			fmt.Fprintf(w, "# code %d %s: %s -> %s\n", c.Code, c.Status, orNone(c.Old), orNone(c.New))
		}
		if d.Status == "modified" {
			for _, c := range d.Sections {
				fmt.Fprintf(w, "# %s %s: %s -> %s\n", c.Section, c.Status, orNone(oneLine(c.Old, 60)), orNone(oneLine(c.New, 60)))
			}
		}
	}
}

func orNone(s string) string {
	if s == "" {
		return "(none)"
	}
	return s
}

func printHistory(w io.Writer, h *ops.HistoryResult) {
	if h.Total == 0 {
		fmt.Fprintln(w, "no operations")
	}
	for _, op := range h.Operations {
		fmt.Fprintf(w, "%s  %s  %s, %d files", op.ID, op.Time.Local().Format("2006-01-02 15:04:05"), op.Kind, op.FileCount)
		if op.RolledBack {
			fmt.Fprint(w, " (rolled back)")
		}
		if op.Note != "" {
			fmt.Fprintf(w, "  %s", oneLine(op.Note, 80))
		}
		fmt.Fprintln(w)
	}
}

func printValidation(w io.Writer, r *workspace.ValidationReport) {
	for _, i := range r.Issues {
		fmt.Fprintf(w, "%s: %s: %s [%s]\n", i.Severity, i.Path, i.Message, i.Code)
	}
	verdict := "OK"
	if !r.OK {
		verdict = "FAILED"
	}
	fmt.Fprintf(w, "%s: %d files checked, %d errors, %d warnings\n", verdict, r.Checked, r.Errors, r.Warnings)
}

func printRepack(w io.Writer, r *workspace.RepackResult) {
	field(w, "Written", "%s", r.OutputPath)
	field(w, "Backup", "%s", r.BackupPath)
	field(w, "Contents", "%d files, %d bytes; %d staged changes applied, %d strings added", r.FileCount, r.Size, r.Applied, r.StringsAdded)
	field(w, "Validation", "%d errors, %d warnings", r.Validation.Errors, r.Validation.Warnings)
}

func printKBHits(w io.Writer, r *ops.KBHits) {
	if len(r.Hits) == 0 {
		fmt.Fprintln(w, "no matches")
	}
	for _, h := range r.Hits {
		fmt.Fprintf(w, "%s  %s  [%s]\n  %s\n", h.KBID, h.Title, strings.Trim(h.Topic+" / "+h.Category, " /"), oneLine(h.Snippet, 600))
	}
}

func printKBRecord(w io.Writer, r *ops.KBRecord) {
	fmt.Fprintf(w, "%s\n%s  %s  %s\n", r.Title, r.KBID, strings.Trim(r.Topic+" / "+r.Category, " /"), r.PubTime)
	if r.SourceURL != "" {
		fmt.Fprintln(w, r.SourceURL)
	}
	fmt.Fprintf(w, "\n%s\n", strings.TrimRight(r.Body, "\r\n"))
}

func printNut(w io.Writer, r *ops.NutResult) {
	if len(r.Entries) == 0 {
		fmt.Fprintln(w, "no matches")
	}
	for _, n := range r.Entries {
		fmt.Fprintf(w, "%s  %s\n", n.Name, oneLine(n.Summary, 200))
		for _, l := range []struct{ label, text string }{{"usage", n.Usage}, {"params", n.Params}, {"returns", n.Returns + " " + n.ReturnsDetail}} {
			if s := oneLine(l.text, 400); s != "" {
				fmt.Fprintf(w, "  %s: %s\n", l.label, s)
			}
		}
		if n.Summary == "" && n.Raw != "" {
			fmt.Fprintf(w, "  %s\n", oneLine(n.Raw, 400))
		}
	}
}
