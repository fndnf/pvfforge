package gui

import (
	"errors"
	"fmt"
	"log"
	"path/filepath"
	"runtime/debug"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"pvfforge/internal/app"
	"pvfforge/internal/kb"
	"pvfforge/internal/presenter"
	"pvfforge/internal/pvf"
	"pvfforge/internal/workspace"
)

const (
	pageBrowse = iota
	pageMedia
	pageCompare
	pageSlimming
	pageStore
	pageChanges
	pageKB
	pageSettings
)

type Startup struct {
	PVF, Ref, Client, KB, Session string
	Encoding                      pvf.Encoding
}

type Dialogs interface {
	OpenFile(title, kind string, exts ...string) (string, error)
	OpenDir(title string) (string, error)
	SaveFile(title, suggested, kind string, exts ...string) (string, error)
}

type App struct {
	p        *presenter.Presenter
	startup  Startup
	dialogs  Dialogs
	reveal   func(path string)
	copyText func(text string) error

	c         *ui.Context
	theme     *ui.Theme
	codeTheme *editor.Theme
	started   bool
	pending   int

	page    *ui.Signal[int]
	info    *ui.Signal[app.InfoSummary]
	opening *ui.Signal[string]
	banner  *ui.Signal[string]
	saving  *ui.Signal[bool]

	scanning *ui.Signal[string]
	ask      *ui.Signal[*question]

	browse  browseState
	media   mediaState
	diffs   compareState
	slim    slimState
	store   storeState
	changes changesState
	kb      kbState
	mcp     mcpState
	arad    aradState
}

func New(p *presenter.Presenter, startup Startup, dialogs Dialogs) *App {
	a := &App{
		p: p, startup: startup, dialogs: dialogs, reveal: func(string) {},
		page:     ui.NewSignal(pageBrowse),
		info:     ui.NewSignalFunc(app.InfoSummary{StagingClean: true}, nil),
		opening:  ui.NewSignal(""),
		banner:   ui.NewSignal(""),
		saving:   ui.NewSignal(false),
		scanning: ui.NewSignal(""),
		ask:      ui.NewSignal[*question](nil),
	}
	a.browse.init()
	a.media.init()
	a.diffs.init()
	a.slim.init()
	a.store.init()
	a.changes.init()
	a.kb.init()
	a.mcp.init(p.Config())
	a.arad.init(p.AradGate())
	return a
}

func (a *App) View() {
	a.c = ui.Current()
	a.theme = newTheme()
	a.c.SetTheme(a.theme)
	a.codeTheme = newCodeTheme(a.theme)

	ui.Column().Style(stFill, s.Background(s.Palette.Background)).Children(func() {
		a.topBar()
		a.statusStrip()
		a.bannerView()
		ui.DynamicOn(a.page.Get, func(page int) {
			ui.Column().Style(stGrow).Children(func() {
				switch page {
				case pageMedia:
					a.mediaView()
				case pageCompare:
					a.compareView()
				case pageSlimming:
					a.slimmingView()
				case pageStore:
					a.storeView()
				case pageChanges:
					a.changesView()
				case pageKB:
					a.kbView()
				case pageSettings:
					a.settingsView()
				default:
					a.browseView()
				}
			})
		})
	})
	a.questionDialog()
	a.aradDialogs()

	ui.Watch(func() string { in := a.info.Get(); return in.PVFPath + "\x00" + in.RefPVFPath }, func(string, string) {
		a.resetPVFPages()
		a.loadPage()
	})
	ui.Watch(func() string { in := a.info.Get(); return fmt.Sprint(in.ClientLoaded, in.ClientDir) }, func(string, string) {
		a.media.resetClient()
		a.slim.resetClient()
		a.loadPage()
	})
	ui.Watch(a.page.Get, func(page, _ int) {
		switch page {
		case pageStore:
			a.storeEnsureLoaded()
		case pageChanges:
			a.loadChanges()
		case pageKB:
			a.searchKB()
		case pageSettings:
			a.aradRefresh(nil)
		default:
			a.loadPage()
		}
	})
	if !a.started {
		a.started = true
		a.c.Post(a.start)
	}
}

func (a *App) resetPVFPages() {
	a.media.resetPVF()
	a.diffs.reset()
	a.slim.reset()
	a.store.resetPVF()
}

func (a *App) loadPage() {
	if a.c == nil {
		return
	}
	switch a.page.Peek() {
	case pageMedia:
		a.mediaLoad()
	case pageCompare:
		a.compareLoad()
	}
}

func (a *App) bg(work func() func()) {
	c := a.c
	a.pending++
	go func() {
		var done func()
		defer func() {
			if r := recover(); r != nil {
				log.Printf("gui: background work panicked: %v\n%s", r, debug.Stack())
				done = func() {
					a.saving.Set(false)
					a.opening.Set("")
					a.scanning.Set("")
					a.arad.abort()
					a.fail("内部错误", fmt.Errorf("%v", r))
				}
			}
			c.Post(func() {
				a.pending--
				if done != nil {
					done()
				}
			})
		}()
		done = work()
	}()
}

func (a *App) scan(what string, work func() func()) bool {
	if a.scanning.Peek() != "" {
		return false
	}
	a.scanning.Set(what)
	a.bg(func() func() {
		done := work()
		return func() {
			a.scanning.Set("")
			done()
		}
	})
	return true
}

func (a *App) fail(title string, err error) {
	a.c.AddToast(ui.Toast{Title: title, Description: err.Error(), Type: "error", Timeout: 8 * time.Second})
}

func (a *App) start() {
	st := a.startup
	if st.PVF != "" {
		a.openPVF(st.PVF, func() error {
			return a.p.OpenPVFWith(st.PVF, st.Ref, st.Session, st.Encoding)
		}, false)
	}
	if st.KB != "" {
		a.openKB(st.KB, false)
	} else if kb.HasEmbedded() {
		a.openEmbeddedKB()
	}
	if st.Client != "" {
		a.openClient(st.Client, false)
	}
	if a.mcp.auto.Peek() {
		a.startMCP()
	}
}

func (a *App) openPVF(path string, open func() error, save bool) {
	a.opening.Set(filepath.Base(path))
	a.banner.Set("")
	a.bg(func() func() {
		err := open()
		var refErr *presenter.RefError
		var encErr *workspace.EncodingMismatchError
		var baseErr *workspace.BaseMismatchError
		opened := err == nil || errors.As(err, &refErr)
		if opened && save {
			if serr := a.p.SaveConfig(); serr != nil && err == nil {
				err = fmt.Errorf("设置未能保存：%w", serr)
			}
		}
		info := a.p.Info()
		return func() {
			a.info.Set(info)
			switch {
			case errors.As(err, &encErr):
				a.banner.Set(fmt.Sprintf("暂存区的修改是按 %s 编码保存的，不能改用 %s 打开。请先导出或回滚这些修改，再切换编码。", encErr.Session, encErr.Opened))
			case errors.As(err, &baseErr):
				a.banner.Set("暂存区的修改属于另一份 PVF（原文件可能已被替换），未打开 " + path + "。重新打开它可以新建会话。")
				a.askNewSession(path, baseErr, open, save)
			case !opened:
				a.banner.Set("无法打开 " + path + "：" + err.Error())
			case err != nil:
				a.banner.Set(err.Error())
			}
			if !opened {
				a.opening.Set("")
				if !a.p.HasPVF() {
					a.resetBrowse()
				}
				return
			}
			if info.Format == pvf.FormatNewNkpi {
				a.c.Toast("这是 NKPI 格式的 PVF，修改功能还在试验阶段：可以修改和新增脚本，只能另存为新文件")
			}
			a.resetBrowse()
			a.resetPVFPages()
			a.changes.reset()
			a.opening.Set("正在建立索引")
			a.reindex(func() {
				a.opening.Set("")
				if a.page.Peek() == pageChanges {
					a.loadChanges()
				}
				a.loadPage()
			})
		}
	})
}

func (a *App) askNewSession(path string, old *workspace.BaseMismatchError, open func() error, save bool) {
	a.ask.Set(&question{
		title: "暂存区的修改属于另一份 PVF",
		detail: fmt.Sprintf("%s 的内容和暂存时不一样，可能已被替换。暂存区里还有 %d 个文件的修改，是基于原来那份 PVF 做的，不能直接用在现在的文件上。\n\n可以新建会话来打开它。旧的暂存内容不会删除，原会话目录会改名保留（加上 -old-时间）：\n%s",
			path, old.Files, old.Dir),
		yes: "新建会话并打开", no: "取消",
		do: func() {
			a.openPVF(path, func() error {
				kept, err := a.p.OpenInNewSession(old.Dir, open)
				if kept != "" {
					a.c.Post(func() {
						a.c.AddToast(ui.Toast{Title: "旧的暂存内容已保留", Description: kept, Type: "success", Timeout: 8 * time.Second})
					})
				}
				return err
			}, save)
		},
	})
}

func (a *App) reindex(then func()) {
	a.bg(func() func() {
		err := a.p.RefreshIndex()
		info, cats := a.p.Info(), a.p.Categories()
		return func() {
			if err != nil {
				a.fail("索引建立失败", err)
			}
			a.info.Set(info)
			a.browse.cats.Set(cats)
			a.search()
			if a.browse.mode.Peek() == modeTree {
				a.loadTree()
			}
			if then != nil {
				then()
			}
		}
	})
}

func (a *App) openClient(dir string, save bool) {
	a.bg(func() func() {
		err := a.p.OpenClientDir(dir)
		if err == nil && save {
			err = a.p.SaveConfig()
		}
		info := a.p.Info()
		return func() {
			a.info.Set(info)
			if err != nil {
				a.fail("客户端贴图目录无法使用", err)
				return
			}
			a.reloadDocs()
		}
	})
}

func (a *App) openKB(dir string, save bool) {
	a.bg(func() func() {
		err := a.p.OpenKB(dir)
		if err == nil && save {
			err = a.p.SaveConfig()
		}
		info := a.p.Info()
		return func() {
			a.info.Set(info)
			if err != nil {
				a.fail("知识库无法使用", err)
				return
			}
			a.searchKB()
		}
	})
}

func (a *App) openEmbeddedKB() {
	a.bg(func() func() {
		err := a.p.OpenEmbeddedKB()
		info := a.p.Info()
		return func() {
			a.info.Set(info)
			if err != nil {
				return
			}
			a.searchKB()
		}
	})
}

func (a *App) pick(dialog func() (string, error), use func(path string)) {
	a.bg(func() func() {
		path, err := dialog()
		return func() {
			if err != nil {
				a.fail("无法打开选择窗口", err)
			} else if path != "" {
				use(path)
			}
		}
	})
}

func (a *App) choosePVF() {
	if a.busy() || a.busyScanning() {
		return
	}
	a.pick(func() (string, error) { return a.dialogs.OpenFile("打开 PVF", "PVF 文件", "pvf") }, func(path string) {
		a.guardDrafts("打开另一个 PVF", func() {
			if !a.busy() && !a.busyScanning() {
				a.openPVF(path, func() error { return a.p.OpenPVF(path) }, true)
			}
		})
	})
}

func (a *App) chooseRef() {
	if a.busy() || a.busyScanning() {
		return
	}
	if !a.p.HasPVF() {
		a.c.Toast("请先打开主 PVF，再挂载参考 PVF")
		return
	}
	a.pick(func() (string, error) { return a.dialogs.OpenFile("选择参考 PVF（只读）", "PVF 文件", "pvf") }, func(path string) {
		a.bg(func() func() {
			err := a.p.MountRefPVF(path)
			if err == nil {
				err = a.p.SaveConfig()
			}
			info := a.p.Info()
			return func() {
				a.info.Set(info)
				if err != nil {
					a.fail("参考 PVF 未挂载", err)
					return
				}
				a.c.Toast("已挂载参考 PVF：" + filepath.Base(path))
				a.resetPVFPages()
				a.loadPage()
				a.reloadDocs()
			}
		})
	})
}

func (a *App) chooseClient() {
	a.pick(func() (string, error) { return a.dialogs.OpenDir("选择客户端目录或 ImagePacks2") }, func(path string) {
		a.openClient(path, true)
	})
}

func (a *App) chooseKB() {
	a.pick(func() (string, error) { return a.dialogs.OpenDir("选择知识库目录") }, func(path string) { a.openKB(path, true) })
}

func (a *App) busy() bool {
	if a.opening.Peek() != "" || a.saving.Peek() {
		a.c.Toast("请等待当前操作完成")
		return true
	}
	return false
}

func (a *App) busyScanning() bool {
	if what := a.scanning.Peek(); what != "" {
		a.c.Toast(what + "，请等待完成")
		return true
	}
	return false
}

func (a *App) refreshInfo() {
	a.bg(func() func() {
		info := a.p.Info()
		return func() { a.info.Set(info) }
	})
}

func (a *App) jumpToBrowsePath(pvfPath string) {
	if pvfPath == "" {
		return
	}
	a.page.Set(pageBrowse)
	a.openDocAndReveal(pvfPath)
}

func (a *App) openDocAndReveal(pvfPath string) {
	b := &a.browse
	norm := pvf.NormalizePath(pvfPath)
	for i, r := range norm {
		if r == '/' {
			b.expanded.Add(norm[:i+1])
		}
	}
	if d := b.cur.Peek(); d != nil && d.path == norm && b.loading.Peek() == "" {
		b.selNode.Set(norm)
		a.revealInList(d.item.Peek())
		return
	}
	a.open(norm, true)
}

type question struct {
	title, detail string
	yes, no       string
	danger        bool
	do            func()

	// alt is an optional second way to go on.
	alt   string
	altDo func()
}

func (a *App) questionDialog() {
	ui.DialogFor(a.ask, func(q *question, panel ui.Element) {
		panel.Style(s.Width(440), s.Padding(20), s.Gap(12)).Label(q.title)
		ui.Text(q.title).Style(s.FontSize(16), s.FontWeight(s.Semibold))
		ui.ScrollView().Style(s.MaxHeight(320), s.Width(s.Fill)).Children(func() {
			ui.Text(q.detail).Style(stMuted, s.LineHeight(1.6), s.Width(s.Fill)).Selectable()
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Justify(s.End), s.Padding(6, 0, 0, 0)).Children(func() {
			if q.no != "" {
				ui.Button(q.no).OnClick(func() { a.ask.Set(nil) })
			}
			if q.alt != "" {
				ui.Button(q.alt).Style(s.TextColor(s.Palette.Danger)).OnClick(func() {
					a.ask.Set(nil)
					q.altDo()
				})
			}
			yes := ui.PrimaryButton(q.yes).OnClick(func() {
				a.ask.Set(nil)
				if q.do != nil {
					q.do()
				}
			})
			if q.danger {
				yes.Style(s.Background(s.Palette.Danger), s.TextColor(s.Hex("#1B0B0A")), s.Hover(s.Background(s.Hex("#F57F78"))))
			}
		})
	})
}

func (a *App) guardDrafts(action string, do func()) {
	drafts := a.drafts()
	if len(drafts) == 0 {
		do()
		return
	}
	a.ask.Set(&question{
		title:  "有未应用的修改",
		detail: action + "会丢弃这些文件尚未应用到暂存区的修改（含可视化编辑器与代码视图）：\n" + listPaths(drafts, 8),
		yes:    "丢弃并继续", no: "取消", danger: true,
		do: do,
	})
}

func (a *App) guardQuit(quit func()) {
	drafts := a.drafts()
	if len(drafts) == 0 {
		quit()
		return
	}
	a.ask.Set(&question{
		title:  "有未应用的修改",
		detail: "这些文件的修改还没有应用到暂存区（含可视化编辑器与代码视图），直接退出会丢失：\n" + listPaths(drafts, 8),
		yes:    "应用并退出", no: "取消", alt: "丢弃并退出",
		do: func() {
			if !a.busy() {
				// Edits made while the drafts are being applied are asked about again.
				a.applyDrafts(drafts, func() { a.guardQuit(quit) })
			}
		},
		altDo: quit,
	})
}

func listPaths(paths []string, limit int) string {
	out := ""
	for i, p := range paths {
		if i == limit {
			return out + fmt.Sprintf("\n… 等 %d 个文件", len(paths))
		}
		out += "\n· " + p
	}
	return out
}
