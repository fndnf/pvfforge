package gui

import (
	"cmp"
	"fmt"
	"path/filepath"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"pvfforge/internal/pvf"
)

func (a *App) topBar() {
	ui.Row().Style(s.Width(s.Fill), s.Height(52), s.NoShrink(true), s.Align(s.Center), s.Gap(16), s.Padding(0, 16),
		s.Background(colBar)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
			if bmp := appIconBitmap(); bmp != nil {
				ui.Image(bmp).Fit(ui.Contain).Style(s.Width(24), s.Height(24), s.NoShrink(true))
			}
			ui.Text("PvfForge").Style(s.FontSize(16), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.NoWrap(true), s.NoShrink(true))
		})
		pages := ui.Segmented(a.page, "浏览编辑", "贴图动画", "双包对比", "体检瘦身", "素材商店", "变更打包", "知识库", "设置")
		pages.Label("页面")

		for i, name := range map[int]string{
			pageBrowse: "浏览与编辑", pageMedia: "贴图与动画", pageCompare: "双包对比与搬运", pageSlimming: "体检与瘦身", pageStore: "素材商店", pageChanges: "变更与打包", pageSettings: "设置与 MCP",
		} {
			pages.Choice(i).Label(name)
		}
		ui.Spacer()
		ui.Row().Style(s.Gap(8), s.NoShrink(true)).Children(func() {
			ui.PrimaryButton("打开 PVF").OnClick(a.choosePVF).Tooltip("选择要编辑的 Script.pvf（原文件只读）")
		})
	})
}

func (a *App) statusStrip() {
	ui.Row().Style(s.Width(s.Fill), s.Height(30), s.NoShrink(true), s.Align(s.Center), s.Gap(18), s.Padding(0, 16),
		s.Background(colBar), s.BorderWidth(1, 0), s.BorderColor(s.Palette.Border), s.FontSize(12)).Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Grow(1), s.MinWidth(0)).Children(func() {
			working := func() string { return cmp.Or(a.opening.Get(), a.scanning.Get()) }
			ui.Show(func() bool { return working() != "" }, func() {
				ui.Spinner().Style(s.Width(13), s.Height(13))
				ui.Text(func() string { return working() + "…" }).Style(stOneLine)
			}, func() {
				ui.Text(func() string {
					in := a.info.Get()
					if in.FileCount == 0 {
						return "未打开 PVF"
					}
					if in.RefPVFPath != "" && a.p.HasRef() {
						return in.PVFPath + "　参考：" + filepath.Base(in.RefPVFPath)
					}
					return in.PVFPath
				}).Style(stOneLine, stMuted)
			})
		})
		a.pill("编码", func() (string, bool) { in := a.info.Get(); return string(in.Encoding), in.FileCount > 0 }, nil)
		ui.Show(func() bool { return a.info.Get().Format == pvf.FormatNewNkpi }, func() {
			tag("NKPI 试验", s.Hex("#E9B04A")).Tooltip("可以修改和新增脚本，只能另存为新文件；导出的 PVF 还没有在游戏里验证过，请先备份")
		})
		a.pill("文件", func() (string, bool) { n := a.info.Get().FileCount; return thousands(n), n > 0 }, nil)
		a.pill("已暂存", func() (string, bool) { n := a.info.Get().StagedFiles; return thousands(n), n > 0 },
			func() { a.page.Set(pageChanges) })
		a.pill("NPK 图标", func() (string, bool) { in := a.info.Get(); return thousands(in.IMGCount), in.ClientLoaded },
			func() {
				if !a.info.Get().ClientLoaded {
					a.chooseClient()
				} else {
					a.page.Set(pageMedia)
				}
			})
		a.pill("知识库", func() (string, bool) {
			in := a.info.Get()
			if in.KBLoaded && in.KBEmbedded {
				return "内置", true
			}
			if in.KBLoaded {
				return "外部", true
			}
			return "未配置", false
		}, func() { a.page.Set(pageSettings) })
		a.pill("MCP", func() (string, bool) {
			if a.mcp.running.Get() {
				return "运行中", true
			}
			return "未启动", false
		}, func() { a.page.Set(pageSettings) })
	})
}

func (a *App) pill(name string, value func() (text string, on bool), click func()) {
	el := ui.ButtonBase()
	if click == nil {
		el = ui.Row()
	} else {
		el.OnClick(click).Style(s.Hover(s.Background(s.Palette.SurfaceHover)))
	}
	el.Style(s.Gap(6), s.Align(s.Center), s.NoShrink(true), s.Padding(2, 4), s.Radius(4)).Children(func() {
		ui.Text(name).Style(stMuted, s.NoWrap(true))
		ui.Text(func() string {
			if t, _ := value(); t != "" {
				return t
			}
			return "—"
		}).Style(s.NoWrap(true), s.FontWeight(s.Semibold), s.TextColor(func() s.Color {
			if _, on := value(); on {
				return s.Palette.Accent
			}
			return s.Palette.TextMuted
		}))
	})
}

func (a *App) bannerView() {
	ui.Show(func() bool { return a.banner.Get() != "" }, func() {
		ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(12), s.Padding(8, 16), s.Align(s.Center),
			s.Background(s.Hex("#3A1F20"))).Children(func() {
			ui.Text(a.banner).Style(s.Grow(1), s.MinWidth(0), s.LineHeight(1.5)).Selectable()
			ui.Button("关闭提示").OnClick(func() { a.banner.Set("") })
		})
	})
}

func thousands(n int) string {
	t := fmt.Sprint(n)
	for i := len(t) - 3; i > 0; i -= 3 {
		t = t[:i] + "," + t[i:]
	}
	return t
}
