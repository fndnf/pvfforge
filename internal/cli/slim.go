package cli

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"pvfforge/internal/mcp/ops"
	"pvfforge/internal/slimming"
)

type listFlag struct{ p *[]string }

func (f listFlag) String() string { return "" }

func (f listFlag) Set(s string) error {
	*f.p = append(*f.p, s)
	return nil
}

const defaultShown = 20

func setupSlimPVF(fs *flag.FlagSet) func(*env, []string) error {
	var r ops.PVFAnalyzeRequest
	var s ops.PVFSlimRequest
	fs.Var(listFlag{&r.KeepPrefixes}, "keep-prefix", "protect files below this path `prefix` (repeatable)")
	fs.Var(listFlag{&r.KeepPaths}, "keep-path", "protect the file at this `path` (repeatable)")
	fs.BoolVar(&r.NoStringTable, "no-stringtable", false, "skip counting unused strings")
	fs.IntVar(&r.Limit, "limit", 0, "maximum `number` of entries listed (default 20, with --json all)")
	fs.BoolVar(&s.IncludeSafeOrphans, "apply-safe", false, "stage the deletion of all safe orphans")
	fs.BoolVar(&s.IncludeZombies, "apply-zombies", false, "stage the removal of all zombie registrations that are not locked")
	paths := fs.String("paths", "", "stage the deletion of these orphans, separated by commas; or @`file` or -, one path per line")
	dryRunFlag(fs, &s.DryRun)
	noteFlag(fs, &s.Note)
	return func(e *env, args []string) error {
		if err := none(args); err != nil {
			return err
		}
		if *paths != "" {
			sep := ","
			if *paths == "-" || strings.HasPrefix(*paths, "@") {
				sep = "\n"
			}
			data, err := e.jsonArg("paths", *paths)
			if err != nil {
				return err
			}
			for p := range strings.SplitSeq(string(data), sep) {
				if p = strings.TrimSpace(p); p != "" {
					s.Orphans = append(s.Orphans, p)
				}
			}
			if len(s.Orphans) == 0 {
				return usagef("--paths names no files")
			}
		}
		shown := r.Limit
		if shown <= 0 {
			shown = defaultShown
		}
		if !s.IncludeSafeOrphans && !s.IncludeZombies && len(s.Orphans) == 0 {
			return show(e, func(w io.Writer, a *ops.PVFAnalysis) { printPVFAnalysis(w, a, shown) })(e.ses.AnalyzePVF(r))
		}
		s.KeepPrefixes, s.KeepPaths = r.KeepPrefixes, r.KeepPaths
		res, err := e.ses.SlimPVF(s)
		if err != nil && res != nil {
			e.fail(err, res)
			return errReported
		}
		return show(e, func(w io.Writer, r *ops.PVFSlimResult) { printPVFSlim(w, r, shown) })(res, err)
	}
}

func setupSlimClient(fs *flag.FlagSet) func(*env, []string) error {
	var r ops.ClientAnalyzeRequest
	var x ops.ClientExportRequest
	fs.StringVar(&r.WhitelistPath, "whitelist", "", "local text `file` of images to keep, one path, directory/ or * pattern per line")
	fs.Var(listFlag{&r.KeepPrefixes}, "keep-prefix", "keep images below this path `prefix` (repeatable)")
	fs.BoolVar(&r.MissingOnly, "missing-only", false, "only report images the PVF uses but the client lacks")
	fs.IntVar(&r.Limit, "limit", 0, "maximum `number` of entries listed (default 20, with --json all)")
	fs.StringVar(&x.OutputDir, "export", "", "write NPK files to this `dir`, never the client itself")
	fs.StringVar(&x.Mode, "mode", "", "with --export: slim|patch; a full copy without unused images (default), or only the images the PVF uses")
	fs.BoolVar(&x.DryRun, "dry-run", false, "with --export: compute the result without writing anything")
	return func(e *env, args []string) error {
		if err := none(args); err != nil {
			return err
		}
		if x.OutputDir == "" {
			if x.Mode != "" || x.DryRun {
				return usagef("--mode and --dry-run need --export")
			}
			shown := r.Limit
			if shown <= 0 {
				shown = defaultShown
			}
			return show(e, func(w io.Writer, a *ops.ClientAnalysis) { printClientAnalysis(w, a, shown, r.MissingOnly) })(e.ses.AnalyzeClient(r))
		}
		if x.Mode != "" && x.Mode != string(slimming.ExportSlim) && x.Mode != string(slimming.ExportPatch) {
			return usagef("--mode must be slim or patch")
		}
		if r.MissingOnly {
			return usagef("--missing-only cannot be combined with --export")
		}
		x.WhitelistPath, x.KeepPrefixes = r.WhitelistPath, r.KeepPrefixes
		res, err := e.ses.ExportClient(x)
		if err != nil && res != nil {
			e.fail(err, res)
			return errReported
		}
		return show(e, printClientExport)(res, err)
	}
}

func megabytes(n int64) string { return fmt.Sprintf("%.1f MB", float64(n)/(1<<20)) }

func listed[T any](w io.Writer, title string, list []T, total, shown int, line func(T) string) {
	if total == 0 {
		return
	}
	fmt.Fprintf(w, "\n%s (%d):\n", title, total)
	list = list[:min(len(list), shown)]
	for _, v := range list {
		fmt.Fprintf(w, "  %s\n", line(v))
	}
	more(w, len(list), total)
}

func printPVFAnalysis(w io.Writer, a *ops.PVFAnalysis, shown int) {
	fmt.Fprintf(w, "PVF 体检: %d 个文件, %s\n", a.TotalFiles, megabytes(a.TotalBytes))
	fmt.Fprintf(w, "安全孤儿 (safe): %d 个, %s — 未注册且无引用, 用 --apply-safe 暂存删除\n", a.SafeCount, megabytes(a.SafeBytes))
	fmt.Fprintf(w, "待复核孤儿 (review): %d 个, %s — 可能被动态加载, 确认后用 --paths 删除\n", a.ReviewCount, megabytes(a.ReviewBytes))
	fmt.Fprintf(w, "受保护跳过 (protected): %d 个\n", a.ProtectedSkippedCount)
	fmt.Fprintf(w, "僵尸注册 (zombie .lst): %d 条, 可清理 %d 条 — 用 --apply-zombies 清理\n", a.ZombiesTotal, a.ZombiesRemovable)
	if a.StringTableChecked {
		fmt.Fprintf(w, "未使用字符串: %d / %d, %s — 仅供参考, 不会删除\n", a.UnusedStringCount, a.StringCount, megabytes(a.UnusedStringBytes))
	}
	listed(w, "孤儿文件", a.Orphans, a.OrphansTotal, shown, func(o slimming.OrphanFile) string {
		return fmt.Sprintf("%-6s %9d  %s", o.Tier, o.Packed, o.Path)
	})
	listed(w, "僵尸注册", a.ZombieLstEntries, a.ZombiesTotal, shown, func(z slimming.ZombieLstEntry) string {
		s := fmt.Sprintf("%s: %d -> %s", z.LstPath, z.Code, z.RelPath)
		if z.Locked != "" {
			s += " (锁定: " + z.Locked + ")"
		}
		return s
	})
	printSomeWarnings(w, a.Warnings)
}

func printPVFSlim(w io.Writer, r *ops.PVFSlimResult, shown int) {
	verb := "已暂存"
	if r.DryRun {
		verb = "预演, 未暂存任何改动"
	}
	fmt.Fprintf(w, "%s: 删除 %d 个文件 (%s), 清理 %d 条僵尸注册, 跳过 %d 项\n", verb, r.DeletedCount, megabytes(r.ReclaimedBytes), r.ZombiesRemovedCount, r.SkippedCount)
	listed(w, "删除", r.Deleted, r.DeletedCount, shown, func(p string) string { return p })
	listed(w, "清理注册", r.ZombiesRemoved, r.ZombiesRemovedCount, shown, func(z slimming.LstRef) string { return fmt.Sprintf("%s: %d", z.LstPath, z.Code) })
	listed(w, "跳过", r.Skipped, r.SkippedCount, shown, func(s slimming.SlimSkip) string { return s.Path + ": " + s.Reason })
	if len(r.OpIDs) > 0 {
		fmt.Fprintf(w, "\n操作 %s; 用 rollback --op 撤销, repack 写出新 PVF\n", strings.Join(r.OpIDs, ", "))
	}
}

func printClientAnalysis(w io.Writer, a *ops.ClientAnalysis, shown int, missingOnly bool) {
	fmt.Fprintf(w, "客户端: %s\n", a.Dir)
	fmt.Fprintf(w, "合计: %d 个 NPK, %d 个 IMG, %s\n", a.TotalClientNPKs, a.TotalClientIMGs, megabytes(a.TotalClientBytes))
	if !missingOnly {
		fmt.Fprintf(w, "PVF 引用: %d 个 IMG; 白名单保留: %d 个 IMG\n", a.ReferencedCount, a.WhitelistedCount)
		fmt.Fprintf(w, "可精简: %d 个 IMG, 涉及 %d 个 NPK, %s (精简后 %s)\n", a.ReclaimableIMGsTotal, a.ReclaimableNPKsTotal, megabytes(a.ReclaimableBytes), megabytes(a.SlimmedBytes))
	}
	fmt.Fprintf(w, "缺图: %d 个 (其中 %d 个为模板路径, 通常无害)\n", a.MissingTotal, a.MissingTemplates)
	listed(w, "缺图", a.MissingImages, a.MissingTotal, shown, func(m slimming.MissingImage) string {
		return fmt.Sprintf("%s  <- %d 个文件, 如 %s", m.Path, m.RefCount, strings.Join(m.Samples[:min(len(m.Samples), 2)], ", "))
	})
	if !missingOnly {
		listed(w, "可精简 NPK", a.ReclaimableNPKs, a.ReclaimableNPKsTotal, shown, func(n slimming.ReclaimableNPK) string {
			action := fmt.Sprintf("移除 %d/%d 个 IMG", n.RemovableIMGs, n.TotalIMGs)
			if n.Drop {
				action = "整包移除"
			}
			return fmt.Sprintf("%10s  %s  %s", megabytes(n.ReclaimableBytes), n.NPK, action)
		})
	}
	printSomeWarnings(w, a.Warnings)
}

func printClientExport(w io.Writer, r *slimming.ClientExportResult) {
	verb := "已导出"
	if r.DryRun {
		verb = "预演, 未写入任何文件"
	}
	fmt.Fprintf(w, "%s (%s): %s\n", verb, r.Mode, r.OutputDir)
	fmt.Fprintf(w, "输出: %d 个 NPK, %d 个 IMG, %s; 源客户端 %s\n", r.Files, r.Images, megabytes(r.OutputBytes), megabytes(r.SourceBytes))
	if r.Mode == slimming.ExportSlim {
		fmt.Fprintf(w, "节省 %s: 原样复制 %d, 重新打包 %d, 移除 %d\n", megabytes(r.SavedBytes), r.CopiedNPKs, r.RepackedNPKs, r.DroppedNPKs)
	}
	for _, f := range r.OutputFiles {
		fmt.Fprintf(w, "  %s\n", f)
	}
	printSomeWarnings(w, r.Warnings)
}

func printSomeWarnings(w io.Writer, warnings []string) {
	n := min(len(warnings), defaultShown)
	printWarnings(w, warnings[:n])
	if n < len(warnings) {
		fmt.Fprintf(w, "... %d more warnings\n", len(warnings)-n)
	}
}
