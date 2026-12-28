package gui

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"pvfforge/internal/pvfpkg"
	"pvfforge/internal/workspace"
)

const (
	storeTabCatalog = iota
	storeTabSources
	storeTabExport
)

var storeCategories = []string{"", "equipment", "set", "apc", "giftbox", "stackable", "monster", "skill", "script", "mixed"}

func storeCategoryLabel(c string) string {
	switch c {
	case "equipment":
		return "装备"
	case "set":
		return "套装"
	case "apc":
		return "APC 人偶"
	case "giftbox":
		return "礼盒/魔盒"
	case "stackable":
		return "道具"
	case "monster":
		return "怪物"
	case "skill":
		return "技能"
	case "script":
		return "NUT 脚本"
	case "mixed":
		return "综合包"
	default:
		return "全部分类"
	}
}

var storeConflictPolicies = []string{"remap", "overwrite", "fail"}

func storePolicyLabel(p string) string {
	switch p {
	case "overwrite":
		return "覆盖已有编号/路径"
	case "fail":
		return "遇冲突中止"
	default:
		return "自动重映射 ID（推荐）"
	}
}

type storeState struct {
	tab   *ui.Signal[int]
	width *ui.Signal[float32]

	loaded  bool
	busy    *ui.Signal[bool]
	seq     int
	sources *ui.Signal[[]pvfpkg.SourceConfig]
	all     []pvfpkg.CatalogItem
	rows    *ui.Signal[[]pvfpkg.CatalogItem]
	errs    *ui.Signal[[]string]
	query   *ui.Signal[string]
	cat     *ui.Signal[string]
	sel     *ui.Signal[string]

	// Selected / local inspected package detail + dry-run preview
	detailSeq  int
	detailBusy *ui.Signal[bool]
	detail     *ui.Signal[*storeDetail]
	policy     *ui.Signal[string]
	overwrite  *ui.Signal[bool]
	convertZH  *ui.Signal[bool]
	planBusy   *ui.Signal[bool]
	plan       *ui.Signal[*workspace.ImportPackageResult]
	planErr    *ui.Signal[string]

	// Add subscription source inputs
	newSrcName *ui.Signal[string]
	newSrcURL  *ui.Signal[string]

	// Export package form
	expRoots  *ui.Signal[string]
	expName   *ui.Signal[string]
	expAuthor *ui.Signal[string]
	expDesc   *ui.Signal[string]
	expClient *ui.Signal[bool]
	expBusy   *ui.Signal[bool]
	expResult *ui.Signal[*workspace.ExportPackageResult]
}

type storeDetail struct {
	LocalPath string
	Catalog   *pvfpkg.CatalogItem
	Summary   *pvfpkg.InspectSummary
}

func catalogKey(it pvfpkg.CatalogItem) string {
	return it.SourceURL + "\x00" + it.ID + "\x00" + it.Version
}

func (st *storeState) init() {
	st.tab = ui.NewSignal(storeTabCatalog)
	st.width = ui.NewSignal[float32](430)
	st.busy = ui.NewSignal(false)
	st.sources = ui.NewSignalFunc[[]pvfpkg.SourceConfig](nil, nil)
	st.rows = ui.NewSignalFunc[[]pvfpkg.CatalogItem](nil, nil)
	st.errs = ui.NewSignalFunc[[]string](nil, nil)
	st.query = ui.NewSignal("")
	st.cat = ui.NewSignal("")
	st.sel = ui.NewSignal("")

	st.detailBusy = ui.NewSignal(false)
	st.detail = ui.NewSignal[*storeDetail](nil)
	st.policy = ui.NewSignal("remap")
	st.overwrite = ui.NewSignal(false)
	st.convertZH = ui.NewSignal(true)
	st.planBusy = ui.NewSignal(false)
	st.plan = ui.NewSignal[*workspace.ImportPackageResult](nil)
	st.planErr = ui.NewSignal("")

	st.newSrcName = ui.NewSignal("")
	st.newSrcURL = ui.NewSignal("")

	st.expRoots = ui.NewSignal("")
	st.expName = ui.NewSignal("")
	st.expAuthor = ui.NewSignal("")
	st.expDesc = ui.NewSignal("")
	st.expClient = ui.NewSignal(false)
	st.expBusy = ui.NewSignal(false)
	st.expResult = ui.NewSignal[*workspace.ExportPackageResult](nil)
}

func (st *storeState) resetPVF() {
	st.plan.Set(nil)
	st.planErr.Set("")
	st.expResult.Set(nil)
}

func (a *App) storeEnsureLoaded() {
	st := &a.store
	st.sources.Set(a.p.PackageSources())
	if !st.loaded {
		st.loaded = true
		a.storeRefresh()
	}
}

func (a *App) storeRefresh() {
	st := &a.store
	st.sources.Set(a.p.PackageSources())
	st.seq++
	seq := st.seq
	st.busy.Set(true)
	a.bg(func() func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		view, err := a.p.RefreshStoreCatalog(ctx)
		return func() {
			if seq != st.seq {
				return
			}
			st.busy.Set(false)
			if err != nil {
				a.fail("刷新素材商店失败", err)
				return
			}
			st.all = view.Items
			st.errs.Set(view.Errors)
			a.storeFilter()
		}
	})
}

func (a *App) storeFilter() {
	st := &a.store
	filtered := pvfpkg.FilterCatalog(st.all, st.query.Peek(), st.cat.Peek())
	st.rows.Set(filtered)
}

func (a *App) storeSelectCatalog(key string) {
	st := &a.store
	if key == "" {
		return
	}
	var picked *pvfpkg.CatalogItem
	for i := range st.all {
		if catalogKey(st.all[i]) == key {
			cp := st.all[i]
			picked = &cp
			break
		}
	}
	if picked == nil {
		return
	}
	st.detailSeq++
	seq := st.detailSeq
	st.detailBusy.Set(true)
	st.plan.Set(nil)
	st.planErr.Set("")
	a.bg(func() func() {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		localPath, sum, err := a.p.ResolveAndInspectPackage(ctx, *picked)
		return func() {
			if seq != st.detailSeq {
				return
			}
			st.detailBusy.Set(false)
			if err != nil {
				a.fail("获取素材包失败", err)
				return
			}
			st.detail.Set(&storeDetail{LocalPath: localPath, Catalog: picked, Summary: sum})
			if a.info.Peek().FileCount > 0 {
				a.storePreviewImport()
			}
		}
	})
}

func (a *App) storeOpenLocalFile() {
	p, err := a.dialogs.OpenFile("选择 .pvfpkg.zip 或散装压缩包", "素材包 / 压缩包", "zip")
	if err != nil || strings.TrimSpace(p) == "" {
		return
	}
	a.storeInspectLocal(p)
}

func (a *App) storeOpenLooseDir() {
	dir, err := a.dialogs.OpenDir("选择散装社区资源目录（自动识别脚本/说明/贴图并转换预览）")
	if err != nil || strings.TrimSpace(dir) == "" {
		return
	}
	a.storeInspectLocal(dir)
}

func (a *App) storeInspectLocal(pkgPath string) {
	st := &a.store
	st.tab.Set(storeTabCatalog)
	st.sel.Set("")
	st.detailSeq++
	seq := st.detailSeq
	st.detailBusy.Set(true)
	st.plan.Set(nil)
	st.planErr.Set("")
	a.bg(func() func() {
		localPath := pkgPath
		sum, err := a.p.InspectLocalPackage(pkgPath)
		if err != nil {
			// Fallback: try converting a loose community directory or .zip!
			if convertedPath, looseSum, looseWarns, lerr := a.p.PackLooseToTemp(pkgPath); lerr == nil {
				localPath = convertedPath
				sum = looseSum
				sum.Warnings = append(sum.Warnings, looseWarns...)
				sum.Warnings = append(sum.Warnings, "已从散装目录/压缩包自动转换；如含复杂说明.txt 或 loadstate.nut 挂载，建议用内置 MCP 让 AI Agent 协助精细识别。")
				err = nil
			}
		}
		return func() {
			if seq != st.detailSeq {
				return
			}
			st.detailBusy.Set(false)
			if err != nil {
				a.fail("无法读取素材包", err)
				return
			}
			st.detail.Set(&storeDetail{LocalPath: localPath, Summary: sum})
			if a.info.Peek().FileCount > 0 {
				a.storePreviewImport()
			}
		}
	})
}

func (a *App) storePreviewImport() {
	st := &a.store
	d := st.detail.Peek()
	if d == nil || d.LocalPath == "" || a.info.Peek().FileCount == 0 {
		st.plan.Set(nil)
		st.planErr.Set("")
		return
	}
	policy := st.policy.Peek()
	overwrite := st.overwrite.Peek()
	convertZH := st.convertZH.Peek()
	st.planBusy.Set(true)
	st.planErr.Set("")
	a.bg(func() func() {
		res, err := a.p.PreviewPackageImport(workspace.ImportPackageRequest{
			PackagePath:       d.LocalPath,
			ConflictPolicy:    policy,
			OverwriteExisting: overwrite,
			AutoConvertZH:     convertZH,
			DryRun:            true,
		})
		return func() {
			st.planBusy.Set(false)
			if err != nil {
				st.plan.Set(nil)
				st.planErr.Set(err.Error())
				return
			}
			st.plan.Set(res)
		}
	})
}

func (a *App) storeCommitImport(withClientPatch bool) {
	st := &a.store
	d := st.detail.Peek()
	if d == nil || d.LocalPath == "" {
		return
	}
	clientOut := ""
	if withClientPatch {
		suggested := "!patch_" + pvfpkg.SanitizeID(d.Summary.Manifest.ID) + ".npk"
		out, err := a.dialogs.SaveFile("导出客户端贴图补丁 NPK", suggested, "NPK 归档", "npk")
		if err != nil || strings.TrimSpace(out) == "" {
			return
		}
		clientOut = out
	}
	policy := st.policy.Peek()
	overwrite := st.overwrite.Peek()
	convertZH := st.convertZH.Peek()
	var res *workspace.ImportPackageResult
	a.change("导入素材包失败", func() (err error) {
		res, err = a.p.CommitPackageImport(workspace.ImportPackageRequest{
			PackagePath:       d.LocalPath,
			ConflictPolicy:    policy,
			OverwriteExisting: overwrite,
			AutoConvertZH:     convertZH,
			ClientPatchOut:    clientOut,
		})
		return err
	}, func() {
		a.storePreviewImport()
		msg := fmt.Sprintf("已导入「%s」：%d 个文件进入暂存区", res.PackageName, len(res.FilesWritten))
		if len(res.RewrittenRefs) > 0 {
			msg += fmt.Sprintf("，自动改写 %d 处引用", len(res.RewrittenRefs))
		}
		if res.ClientPatchWritten != "" {
			msg += "，已生成客户端补丁 NPK"
		}
		a.c.ToastAction(msg, "查看变更打包", func() {
			a.page.Set(pageChanges)
		})
	})
}

func (a *App) storeAddSource(name, rawURL string) {
	st := &a.store
	if err := a.p.AddPackageSource(name, rawURL); err != nil {
		a.fail("添加订阅源失败", err)
		return
	}
	st.newSrcName.Set("")
	st.newSrcURL.Set("")
	st.sources.Set(a.p.PackageSources())
	a.c.Toast("已添加订阅源")
	a.storeRefresh()
}

func (a *App) storeAddLocalDirSource() {
	dir, err := a.dialogs.OpenDir("选择本地素材包目录（包含 index.json 或 .pvfpkg.zip）")
	if err != nil || strings.TrimSpace(dir) == "" {
		return
	}
	a.storeAddSource(filepath.Base(dir), dir)
}

func (a *App) storeRunExport() {
	st := &a.store
	if a.info.Peek().FileCount == 0 {
		a.fail("无法导出", fmt.Errorf("请先打开主 PVF"))
		return
	}
	rawRoots := strings.FieldsFunc(st.expRoots.Peek(), func(r rune) bool {
		return r == '\n' || r == '\r' || r == ',' || r == ';'
	})
	suggested := "package.pvfpkg.zip"
	if n := strings.TrimSpace(st.expName.Peek()); n != "" {
		suggested = pvfpkg.SanitizeID(n) + ".pvfpkg.zip"
	} else if len(rawRoots) > 0 {
		base := strings.TrimSuffix(filepath.Base(strings.TrimSpace(rawRoots[0])), filepath.Ext(strings.TrimSpace(rawRoots[0])))
		if base != "" {
			suggested = pvfpkg.SanitizeID(base) + ".pvfpkg.zip"
		}
	}
	outPath, err := a.dialogs.SaveFile("导出 .pvfpkg.zip 素材包", suggested, "PvfForge 素材包", "zip")
	if err != nil || strings.TrimSpace(outPath) == "" {
		return
	}
	if !strings.HasSuffix(strings.ToLower(outPath), ".zip") {
		outPath += ".pvfpkg.zip"
	}
	name := strings.TrimSpace(st.expName.Peek())
	author := strings.TrimSpace(st.expAuthor.Peek())
	desc := strings.TrimSpace(st.expDesc.Peek())
	bundleClient := st.expClient.Peek()

	st.expBusy.Set(true)
	a.bg(func() func() {
		roots, err := a.p.ResolvePackageRoots(rawRoots)
		var res *workspace.ExportPackageResult
		if err == nil {
			res, err = a.p.ExportPackage(workspace.ExportPackageRequest{
				Roots:              roots,
				OutPath:            outPath,
				Name:               name,
				Author:             author,
				Description:        desc,
				BundleClientAssets: bundleClient,
			})
		}
		return func() {
			st.expBusy.Set(false)
			if err != nil {
				a.fail("打包导出失败", err)
				return
			}
			st.expResult.Set(res)
			a.c.ToastAction(fmt.Sprintf("已导出素材包：%s（%d 个文件）", filepath.Base(res.OutPath), len(res.Manifest.Files)), "立即预览导入", func() {
				a.storeInspectLocal(res.OutPath)
			})
		}
	})
}

func (a *App) storeView() {
	st := &a.store
	a.afterTyping(st.query, a.storeFilter)
	ui.Watch(st.cat.Get, func(string, string) { a.storeFilter() })
	ui.Watch(st.sel.Get, func(key, _ string) { a.storeSelectCatalog(key) })
	ui.Watch(st.policy.Get, func(string, string) { a.storePreviewImport() })
	ui.Watch(st.overwrite.Get, func(bool, bool) { a.storePreviewImport() })
	ui.Watch(st.convertZH.Get, func(bool, bool) { a.storePreviewImport() })

	ui.Row().Style(stToolbar).Children(func() {
		ui.Segmented(st.tab, "素材浏览与导入", "订阅源管理", "打包导出分享").Label("商店功能")
		ui.Spacer()
		ui.Button("打开本地包…").Tooltip("选择 .pvfpkg.zip 或散装 .zip 预览并智能导入").OnClick(a.storeOpenLocalFile).Style(s.NoShrink(true))
		ui.Button("导入散装目录…").Tooltip("选择散装社区资源文件夹，自动识别脚本与贴图并预览导入").OnClick(a.storeOpenLooseDir).Style(s.NoShrink(true))
		ui.Button("刷新商店").OnClick(a.storeRefresh).Disabled(st.busy.Get).Style(s.NoShrink(true))
	})

	ui.DynamicOn(st.tab.Get, func(tab int) {
		ui.Column().Style(stGrow).Children(func() {
			switch tab {
			case storeTabSources:
				a.storeSourcesPage()
			case storeTabExport:
				a.storeExportPage()
			default:
				a.storeCatalogPage()
			}
		})
	})
}

func (a *App) storeCatalogPage() {
	st := &a.store
	ui.Row().Style(stToolbar).Children(func() {
		ui.SearchField(st.query).Placeholder("搜索名称、作者、标签、ID").Label("筛选素材包").Style(s.Width(280), s.MinWidth(140))
		ui.SelectNamed(st.cat, storeCategories, storeCategoryLabel).Label("素材分类").Style(s.Width(140), s.NoShrink(true))
		ui.Text(func() string {
			if st.busy.Get() {
				return "正在拉取订阅源…"
			}
			return fmt.Sprintf("共 %d 个素材包（%d 个已配置订阅源）", len(st.rows.Get()), len(st.sources.Get()))
		}).Style(s.Grow(1), stOneLine, stMuted)
	})

	ui.Show(func() bool { return len(st.errs.Get()) > 0 }, func() {
		ui.Dynamic(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(8, 16), s.Background(s.Hex("#352418")), s.Gap(4)).Children(func() {
				for _, e := range st.errs.Get() {
					ui.Text("订阅源拉取异常：" + e).Style(stSmall, s.TextColor(s.Palette.Warning))
				}
			})
		})
	}, nil)

	ui.Split(st.width, func() {
		ui.Column().Style(stFill, s.Background(colBar)).Children(func() {
			ui.DynamicOn(func() int { return len(st.rows.Get()) }, func(n int) {
				if n == 0 {
					msg := "添加社区/私有订阅源（index.json 网址或本地目录），或直接点击右上角「打开本地包…」导入 .pvfpkg.zip。"
					if len(st.sources.Peek()) > 0 {
						msg = "当前筛选条件下没有匹配的素材包。"
					}
					emptyState("暂无可浏览的素材包", msg, func() {
						ui.Row().Style(s.Gap(8)).Children(func() {
							ui.PrimaryButton("打开本地 .pvfpkg.zip").OnClick(a.storeOpenLocalFile)
							ui.Button("配置订阅源").OnClick(func() { st.tab.Set(storeTabSources) })
						})
					})
					return
				}
				table := ui.Table(st.rows, catalogKey, []ui.TableColumn{
					{Title: "分类", Width: 76},
					{Title: "素材包", MinWidth: 180},
					{Title: "版本/来源", Width: 110, Align: s.End},
				}, func(it pvfpkg.CatalogItem, col int) {
					switch col {
					case 0:
						tag(storeCategoryLabel(it.Category), s.Palette.Accent)
					case 1:
						label := it.Name
						if it.Author != "" {
							label += " · " + it.Author
						}
						ui.Text(label).Style(stOneLine).Tooltip(it.Description)
					case 2:
						sub := "v" + it.Version
						if it.SourceName != "" {
							sub = it.SourceName
						}
						ui.Text(sub).Style(stSmall, s.NoWrap(true))
					}
				}).Select(st.sel).RowHeight(30).RowLabel(func(it pvfpkg.CatalogItem) string { return it.Name }).Label("素材包列表").Style(stGrow)
				table.Rows.SelectionColor(colSelected).SelectionTextColor(s.Palette.Text)
			})
		})
	}, a.storeDetailPane).Reset(430).Label("调整商店列表宽度").Limits(ui.SplitLimits{FirstMin: 300, SecondMin: 460}).Style(stGrow)
}

func (a *App) storeDetailPane() {
	st := &a.store
	ui.Show(st.detailBusy.Get, func() {
		emptyState("正在下载并校验素材包…", "正在验证 SHA256 与清单结构。", nil)
	}, func() {
		ui.DynamicOn(st.detail.Get, func(d *storeDetail) {
			if d == nil || d.Summary == nil {
				emptyState("选择左侧素材包，或打开本地 .pvfpkg.zip",
					"选中后可查看内含装备 / APC / 礼盒条目、依赖贴图、.nut 脚本提示，并在当前 PVF 中执行 Dry-Run 试装预检与一键导入。", func() {
						ui.PrimaryButton("打开本地 .pvfpkg.zip").OnClick(a.storeOpenLocalFile)
					})
				return
			}
			m := d.Summary.Manifest
			ui.ScrollView().Style(stGrow).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(16, 20), s.Gap(14)).Children(func() {
					// Header card
					ui.Column().Style(s.Width(s.Fill), s.Padding(14), s.Radius(6), s.Background(colCard), s.BorderWidth(1), s.BorderColor(colCardLine), s.Gap(6)).Children(func() {
						ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
							ui.Text(m.Name).Style(s.FontSize(17), s.FontWeight(s.Bold))
							tag(storeCategoryLabel(m.Category), s.Palette.Accent)
							ui.Text("v" + m.Version).Style(stSmall)
							if d.Summary.HasNutScripts {
								tag("含 NUT 脚本", s.Palette.Warning)
							}
							if d.Summary.ClientAssetCount > 0 {
								tag(fmt.Sprintf("含 %d 客户端贴图", d.Summary.ClientAssetCount), s.Hex("#58C08A"))
							}
						})
						meta := fmt.Sprintf("ID：%s", m.ID)
						if m.Author != "" {
							meta += "　作者：" + m.Author
						}
						if m.SourceEncoding != "" {
							meta += "　源编码：" + m.SourceEncoding
						}
						meta += fmt.Sprintf("　%d 个 PVF 文件 / %d 条注册 / %s", d.Summary.PVFFileCount, d.Summary.EntryCount, mediaBytes(d.Summary.ArchiveSize))
						ui.Text(meta).Style(stSmall).Selectable()
						if m.Description != "" {
							ui.Text(m.Description).Style(s.LineHeight(1.5)).Selectable()
						}
						for _, w := range d.Summary.Warnings {
							ui.Text("提示：" + w).Style(stSmall, s.TextColor(s.Palette.Warning))
						}
					})

					// Import action & Dry-run preview panel
					ui.Column().Style(s.Width(s.Fill), s.Padding(14), s.Radius(6), s.Background(colBar), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Gap(10)).Children(func() {
						ui.Text("导入到当前 PVF（进入暂存区，可一键回滚）").Style(s.FontWeight(s.Semibold))
						ui.Show(func() bool { return a.info.Get().FileCount == 0 }, func() {
							ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
								ui.Text("请先打开目标 Script.pvf，即可自动执行 ID 冲突预检与一键导入。").Style(stMuted)
								ui.PrimaryButton("打开 PVF").OnClick(a.choosePVF)
							})
						}, func() {
							ui.Row().Style(s.Align(s.Center), s.Gap(10), s.Wrap(true)).Children(func() {
								ui.SelectNamed(st.policy, storeConflictPolicies, storePolicyLabel).Label("冲突策略").Style(s.Width(190))
								ui.Checkbox(st.overwrite, "覆盖同名文件")
								ui.Checkbox(st.convertZH, "自动繁简转换适配编码")
								ui.Button("重新预检").OnClick(a.storePreviewImport).Disabled(st.planBusy.Get)
								ui.PrimaryButton("确认导入到暂存区").OnClick(func() { a.storeCommitImport(false) }).
									Disabled(func() bool { return st.planBusy.Get() || st.planErr.Get() != "" })
								if d.Summary.ClientAssetCount > 0 {
									ui.Button("导入并导出客户端补丁 NPK…").OnClick(func() { a.storeCommitImport(true) }).
										Disabled(func() bool { return st.planBusy.Get() || st.planErr.Get() != "" })
								}
							})

							ui.Show(func() bool { return st.planErr.Get() != "" }, func() {
								ui.Text(func() string { return "预检失败：" + st.planErr.Get() }).Style(s.TextColor(s.Palette.Danger), s.LineHeight(1.5)).Selectable()
							}, nil)

							ui.DynamicOn(st.plan.Get, func(plan *workspace.ImportPackageResult) {
								if plan == nil {
									return
								}
								ui.Column().Style(s.Gap(6)).Children(func() {
									ui.Text(fmt.Sprintf("试装预检通过：将写入 %d 个文件（跳过 %d 个）、注册 %d 个条目、自动联动改写 %d 处内部引用、应用 %d 处文本补丁。",
										len(plan.FilesWritten), len(plan.FilesSkipped), len(plan.Entries), len(plan.RewrittenRefs), len(plan.TextPatchesApplied))).
										Style(s.TextColor(s.Palette.Success), s.LineHeight(1.4))

									if len(plan.Entries) > 0 {
										ui.Text("编号分配与路径预览：").Style(stSmall, s.FontWeight(s.Semibold))
										for _, e := range plan.Entries {
											codeStr := fmt.Sprintf("%d", e.NewCode)
											if e.CodeRemapped {
												codeStr = fmt.Sprintf("%d → %d（已自动避让冲突）", e.OldCode, e.NewCode)
											}
											pathStr := e.NewPath
											if e.PathRemapped {
												pathStr = fmt.Sprintf("%s → %s", e.OldPath, e.NewPath)
											}
											ui.Text(fmt.Sprintf("• [%s] %s  |  %s", e.Registry, codeStr, pathStr)).Style(stSmall).Selectable()
										}
									}

									if len(plan.RewrittenRefs) > 0 {
										ui.Text(fmt.Sprintf("自动联动改写引用（%d 处）：", len(plan.RewrittenRefs))).Style(stSmall, s.FontWeight(s.Semibold))
										for i, rw := range plan.RewrittenRefs {
											if i >= 12 {
												ui.Text(fmt.Sprintf("… 其余 %d 处省略", len(plan.RewrittenRefs)-i)).Style(stSmall)
												break
											}
											ui.Text(fmt.Sprintf("• %s %s：%s → %s", rw.SourcePath, rw.Section, rw.OldValue, rw.NewValue)).Style(stSmall)
										}
									}

									if len(plan.MissingExternalRefs) > 0 {
										ui.Text(fmt.Sprintf("注意：发现 %d 处目标 PVF 中不存在的外部引用：", len(plan.MissingExternalRefs))).Style(stSmall, s.TextColor(s.Palette.Warning), s.FontWeight(s.Semibold))
										for i, mr := range plan.MissingExternalRefs {
											if i >= 10 {
												break
											}
											ui.Text(fmt.Sprintf("• %s %s 引用了编号 %d（%s）", mr.SourcePath, mr.Section, mr.Code, strings.Join(mr.Registries, "/"))).
												Style(stSmall, s.TextColor(s.Palette.Warning))
										}
									}

									for _, w := range plan.Warnings {
										ui.Text("警告：" + w).Style(stSmall, s.TextColor(s.Palette.Warning))
									}
								})
							})
						})
					})

					// Package manifest details
					if len(m.Entries) > 0 {
						ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
							ui.Text(fmt.Sprintf("包含注册条目（%d）", len(m.Entries))).Style(s.FontWeight(s.Semibold))
							for _, e := range m.Entries {
								line := fmt.Sprintf("[%s] %d  %s", e.Registry, e.Code, e.Path)
								if e.Name != "" {
									line += "  (" + e.Name + ")"
								}
								ui.Text(line).Style(stSmall).Selectable()
							}
						})
					}
					if len(m.TextPatches) > 0 {
						ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
							ui.Text(fmt.Sprintf("声明式脚本补丁（%d）", len(m.TextPatches))).Style(s.FontWeight(s.Semibold))
							for _, tp := range m.TextPatches {
								ui.Text(fmt.Sprintf("[%s] %s：%s", tp.Mode, tp.Path, strings.TrimSpace(tp.Content))).Style(stSmall).Selectable()
							}
						})
					}
					if len(m.RequiredClientImages) > 0 {
						ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
							ui.Text(fmt.Sprintf("关联客户端贴图（%d）", len(m.RequiredClientImages))).Style(s.FontWeight(s.Semibold))
							for i, img := range m.RequiredClientImages {
								if i >= 20 {
									ui.Text(fmt.Sprintf("… 其余 %d 项", len(m.RequiredClientImages)-i)).Style(stSmall)
									break
								}
								ui.Text("• " + img).Style(stSmall)
							}
						})
					}
				})
			})
		})
	})
}

func (a *App) storeSourcesPage() {
	st := &a.store
	ui.ScrollView().Style(stGrow).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(20, 24), s.Gap(16)).Children(func() {
			ui.Column().Style(s.Gap(4)).Children(func() {
				ui.Text("素材商店订阅源").Style(s.FontSize(16), s.FontWeight(s.Bold))
				ui.Text("支持添加远程静态 index.json 网址（GitHub / Gitee / 自建站）或本地素材包目录。软件本体不内置游戏版权资源，完全由你订阅的源提供。").Style(stMuted, s.LineHeight(1.5))
			})

			// Add new source form
			ui.Column().Style(s.Width(s.Fill), s.Padding(14), s.Radius(6), s.Background(colCard), s.BorderWidth(1), s.BorderColor(colCardLine), s.Gap(10)).Children(func() {
				ui.Text("添加订阅源").Style(s.FontWeight(s.Semibold))
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.TextInput(st.newSrcName).Placeholder("源名称（可选，如：团队素材库）").Label("订阅源名称").Style(s.Width(200))
					ui.TextInput(st.newSrcURL).Placeholder("https://example.com/index.json 或本地路径").Label("订阅源地址").Style(s.Grow(1))
					ui.PrimaryButton("添加源").OnClick(func() {
						a.storeAddSource(st.newSrcName.Peek(), st.newSrcURL.Peek())
					})
					ui.Button("选择本地目录…").OnClick(a.storeAddLocalDirSource)
				})
			})

			// Configured sources list
			ui.Dynamic(func() {
				list := st.sources.Get()
				if len(list) == 0 {
					ui.Text("尚未添加任何订阅源。可点击「选择本地目录…」挂载一个存放 .pvfpkg.zip 的文件夹，或填写远程 index.json 链接。").Style(stMuted)
					return
				}
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					for _, src := range list {
						cur := src
						ui.Row().Style(s.Width(s.Fill), s.Padding(10, 14), s.Radius(6), s.Background(colBar), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Align(s.Center), s.Gap(12)).Children(func() {
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
								ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
									ui.Text(cur.Name).Style(s.FontWeight(s.Semibold))
									if cur.Enabled {
										tag("已启用", s.Palette.Success)
									} else {
										tag("已停用", s.Palette.TextMuted)
									}
								})
								ui.Text(cur.URL).Style(stSmall, stOneLine).Selectable()
							})
							toggleText := "停用"
							if !cur.Enabled {
								toggleText = "启用"
							}
							ui.Button(toggleText).OnClick(func() {
								if err := a.p.TogglePackageSource(cur.URL, !cur.Enabled); err != nil {
									a.fail("更新订阅源失败", err)
									return
								}
								st.sources.Set(a.p.PackageSources())
								a.storeRefresh()
							})
							ui.Button("删除").OnClick(func() {
								if err := a.p.RemovePackageSource(cur.URL); err != nil {
									a.fail("删除订阅源失败", err)
									return
								}
								st.sources.Set(a.p.PackageSources())
								a.storeRefresh()
							})
						})
					}
				})
			})
		})
	})
}

func (a *App) storeExportPage() {
	st := &a.store
	ui.ScrollView().Style(stGrow).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(20, 24), s.Gap(14)).Children(func() {
			ui.Column().Style(s.Gap(4)).Children(func() {
				ui.Text("从当前 PVF 打包导出 .pvfpkg.zip").Style(s.FontSize(16), s.FontWeight(s.Bold))
				ui.Text("输入一个或多个物品虚拟路径或数字编号（支持装备、套装、礼盒、APC 召唤物等），自动递归收集依赖文件、特效、子物品与注册信息，导出可跨端直接导入的 UTF-8 标准包。").Style(stMuted, s.LineHeight(1.5))
			})

			ui.Show(func() bool { return a.info.Get().FileCount == 0 }, func() {
				emptyState("先打开主 PVF", "打开 Script.pvf 后即可从中挑选装备、礼盒或 APC 一键打包分享。", func() {
					ui.PrimaryButton("打开 PVF").OnClick(a.choosePVF)
				})
			}, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Radius(6), s.Background(colCard), s.BorderWidth(1), s.BorderColor(colCardLine), s.Gap(10)).Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
						ui.Text("打包入口（路径或编号，逗号或换行分隔）").Style(s.FontWeight(s.Semibold))
						ui.Spacer()
						ui.Dynamic(func() {
							if cur := a.browse.cur.Get(); cur != nil && cur.path != "" {
								p := cur.path
								ui.Button("填入当前浏览物品").OnClick(func() { st.expRoots.Set(p) })
							}
						})
					})
					ui.TextInput(st.expRoots).Placeholder("例如：10001 或 stackable/hero_box.stk, equipment/weapon/sword.equ").Label("导出入口").Style(s.Width(s.Fill))

					ui.Row().Style(s.Gap(10)).Children(func() {
						ui.TextInput(st.expName).Placeholder("包名称（可选，默认取主物品名）").Label("包名称").Style(s.Grow(1))
						ui.TextInput(st.expAuthor).Placeholder("作者（可选）").Label("包作者").Style(s.Width(200))
					})
					ui.TextInput(st.expDesc).Placeholder("简介说明（可选）").Label("包简介").Style(s.Width(s.Fill))
					ui.Row().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
						ui.Checkbox(st.expClient, "附带客户端贴图（从已加载的 ImagePacks2 自动提取 .img）")
						ui.Spacer()
						ui.PrimaryButton("选择保存位置并导出…").OnClick(a.storeRunExport).Disabled(st.expBusy.Get)
					})
				})

				ui.DynamicOn(st.expResult.Get, func(res *workspace.ExportPackageResult) {
					if res == nil {
						return
					}
					ui.Column().Style(s.Width(s.Fill), s.Padding(14), s.Radius(6), s.Background(colBar), s.BorderWidth(1), s.BorderColor(s.Palette.Success), s.Gap(6)).Children(func() {
						ui.Text(fmt.Sprintf("打包完成：%s（%s）", res.OutPath, mediaBytes(res.ArchiveSize))).Style(s.TextColor(s.Palette.Success), s.FontWeight(s.Semibold)).Selectable()
						ui.Text(fmt.Sprintf("已打包 %d 个 PVF 文件、%d 条注册记录、%d 个客户端贴图。",
							len(res.Manifest.Files), len(res.Manifest.Entries), len(res.Manifest.ClientAssets))).Style(stSmall)
						for _, w := range res.Warnings {
							ui.Text("提示：" + w).Style(stSmall, s.TextColor(s.Palette.Warning))
						}
						ui.Row().Style(s.Gap(8)).Children(func() {
							ui.Button("在商店页预览导入").OnClick(func() { a.storeInspectLocal(res.OutPath) })
						})
					})
				})
			})
		})
	})
}
