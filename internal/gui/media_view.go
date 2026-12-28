package gui

import (
	"cmp"
	"fmt"
	"image"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"pvfforge/internal/domain"
	"pvfforge/internal/presenter"
)

const (
	mediaNPK = iota
	mediaAnim
)

const mediaCacheBytes = 192 << 20

var (
	mediaZooms  = []int{1, 2, 4}
	mediaSpeeds = []float64{0.5, 1, 2}
)

type mediaState struct {
	tab      *ui.Signal[int]
	width    *ui.Signal[float32]
	zoom     *ui.Signal[int]
	backdrop *ui.Signal[int]

	catalog    *ui.Signal[*presenter.NPKCatalog]
	catalogSeq int
	cataloging *ui.Signal[bool]
	npkQuery   *ui.Signal[string]
	npkRows    *ui.Signal[[]presenter.NPKImageRow]
	npkTotal   *ui.Signal[int]
	npkLimit   int
	npkSel     *ui.Signal[string]
	npkSeq     int
	npkCur     *ui.Signal[*npkDoc]
	npkErr     *ui.Signal[string]

	aniQuery *ui.Signal[string]
	aniRows  *ui.Signal[[]presenter.MediaANIRow]
	aniTotal *ui.Signal[int]
	aniLimit int
	aniSeq   int
	aniBusy  *ui.Signal[bool]
	aniSel   *ui.Signal[string]
	openSeq  int
	aniCur   *ui.Signal[*mediaPlayer]
	aniErr   *ui.Signal[string]
	speed    *ui.Signal[int]
	repeat   *ui.Signal[bool]
}

type npkDoc struct {
	*presenter.NPKImage
	frame  *ui.Signal[int]
	number *ui.Signal[string]
	bitmap *ui.Signal[*ui.Bitmap]
	err    *ui.Signal[string]
	seq    int
}

func (m *mediaState) init() {
	m.tab, m.width = ui.NewSignal(mediaNPK), ui.NewSignal[float32](560)
	m.zoom, m.backdrop = ui.NewSignal(1), ui.NewSignal(1)
	m.catalog, m.cataloging = ui.NewSignal[*presenter.NPKCatalog](nil), ui.NewSignal(false)
	m.npkQuery, m.npkSel, m.npkErr = ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	m.npkRows, m.npkTotal, m.npkLimit = ui.NewSignalFunc[[]presenter.NPKImageRow](nil, nil), ui.NewSignal(0), pageRows
	m.npkCur = ui.NewSignal[*npkDoc](nil)
	m.aniQuery, m.aniSel, m.aniErr = ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	m.aniRows, m.aniTotal, m.aniLimit = ui.NewSignalFunc[[]presenter.MediaANIRow](nil, nil), ui.NewSignal(0), pageRows
	m.aniBusy, m.aniCur = ui.NewSignal(false), ui.NewSignal[*mediaPlayer](nil)
	m.speed, m.repeat = ui.NewSignal(1), ui.NewSignal(true)
}

func (m *mediaState) resetClient() {
	m.catalogSeq++
	m.npkSeq++
	m.catalog.Set(nil)
	m.cataloging.Set(false)
	m.npkRows.Set(nil)
	m.npkTotal.Set(0)
	m.npkSel.Set("")
	m.npkCur.Set(nil)
	m.npkErr.Set("")
	m.resetPlayer()
}

func (m *mediaState) resetPVF() {
	m.aniSeq++
	m.aniRows.Set(nil)
	m.aniTotal.Set(0)
	m.aniBusy.Set(false)
	m.resetPlayer()
}

func (m *mediaState) resetPlayer() {
	m.openSeq++
	m.stopPlaying()
	m.aniSel.Set("")
	m.aniCur.Set(nil)
	m.aniErr.Set("")
}

func (m *mediaState) stopPlaying() {
	if pl := m.aniCur.Peek(); pl != nil {
		pl.pause()
	}
}

func (a *App) mediaLoad() {
	m := &a.media
	if m.tab.Peek() == mediaAnim {
		if a.info.Peek().FileCount > 0 && len(m.aniRows.Peek()) == 0 && !m.aniBusy.Peek() {
			a.mediaANISearch()
		}
		return
	}
	if !a.info.Peek().ClientLoaded || m.catalog.Peek() != nil || m.cataloging.Peek() {
		return
	}
	m.catalogSeq++
	seq := m.catalogSeq
	m.cataloging.Set(true)
	a.bg(func() func() {
		cat, err := a.p.NPKCatalog()
		return func() {
			if seq != m.catalogSeq {
				return
			}
			m.cataloging.Set(false)
			if err != nil {
				a.fail("贴图列表读取失败", err)
				return
			}
			m.catalog.Set(cat)
			a.npkSearch()
		}
	})
}

func (a *App) npkSearch() {
	m := &a.media
	if cat := m.catalog.Peek(); cat != nil {
		rows, total := cat.Search(m.npkQuery.Peek(), m.npkLimit)
		m.npkRows.Set(rows)
		m.npkTotal.Set(total)
	}
}

func (a *App) npkOpen(imgPath string) {
	m := &a.media
	if cur := m.npkCur.Peek(); imgPath == "" || cur != nil && cur.Path == imgPath {
		return
	}
	m.npkSeq++
	seq := m.npkSeq
	a.bg(func() func() {
		img, err := a.p.NPKOpenImage(imgPath)
		return func() {
			if seq != m.npkSeq {
				return
			}
			if err != nil {
				m.npkCur.Set(nil)
				m.npkErr.Set(err.Error())
				return
			}
			d := &npkDoc{
				NPKImage: img, frame: ui.NewSignal(0), number: ui.NewSignal("0"),
				bitmap: ui.NewSignal[*ui.Bitmap](nil), err: ui.NewSignal(""),
			}
			m.npkErr.Set("")
			m.npkCur.Set(d)
			a.npkShow(d, 0)
		}
	})
}

func (a *App) npkShow(d *npkDoc, frame int) {
	if len(d.Frames) == 0 {
		d.err.Set("这个 IMG 没有任何帧")
		return
	}
	frame = min(max(frame, 0), len(d.Frames)-1)
	d.frame.Set(frame)
	d.number.Set(strconv.Itoa(frame))
	d.seq++
	seq := d.seq
	a.bg(func() func() {
		img, err := d.Decode(frame)
		var bitmap *ui.Bitmap
		if err == nil {
			bitmap = ui.NewBitmap(img).Pixelated()
		}
		return func() {
			if seq != d.seq {
				return
			}
			d.bitmap.Set(bitmap)
			if err != nil {
				d.err.Set("此帧无法解码：" + err.Error())
			} else {
				d.err.Set("")
			}
		}
	})
}

func (a *App) npkExport(d *npkDoc) {
	frame := d.frame.Peek()
	suggested := presenter.NPKFrameFileName(d.Path, frame)
	a.pick(func() (string, error) {
		return a.dialogs.SaveFile("导出当前帧 PNG", suggested, "PNG 图片", "png")
	}, func(dest string) {
		a.bg(func() func() {
			file, err := d.ExportPNG(frame, dest)
			return func() {
				if err != nil {
					a.fail("导出失败", err)
					return
				}
				a.c.ToastAction("已导出 "+filepath.Base(file), "在文件夹中显示", func() { a.reveal(file) })
			}
		})
	})
}

func (a *App) mediaANISearch() {
	m := &a.media
	if a.info.Peek().FileCount == 0 {
		return
	}
	query, limit := m.aniQuery.Peek(), m.aniLimit
	m.aniSeq++
	seq := m.aniSeq
	m.aniBusy.Set(true)
	a.bg(func() func() {
		rows, total, err := a.p.MediaListANI(query, limit)
		return func() {
			if seq != m.aniSeq {
				return
			}
			m.aniBusy.Set(false)
			if err != nil {
				a.fail("动画列表读取失败", err)
				return
			}
			m.aniRows.Set(rows)
			m.aniTotal.Set(total)
		}
	})
}

func (a *App) mediaANIOpen(file string) {
	m := &a.media
	if cur := m.aniCur.Peek(); file == "" || cur != nil && cur.Path == file {
		return
	}
	m.stopPlaying()
	m.openSeq++
	seq := m.openSeq
	a.bg(func() func() {
		ani, err := a.p.MediaOpenANI(file)
		return func() {
			if seq != m.openSeq {
				return
			}
			m.stopPlaying()
			if err != nil {
				m.aniCur.Set(nil)
				m.aniErr.Set(err.Error())
				return
			}
			pl := newMediaPlayer(a, ani)
			m.aniErr.Set("")
			m.aniCur.Set(pl)
			pl.show(0)
		}
	})
}

type mediaPlayer struct {
	*presenter.MediaANI
	a       *App
	frame   *ui.Signal[int]
	shot    *ui.Signal[*mediaShot]
	playing *ui.Signal[bool]

	want    int
	shots   map[int]*mediaShot
	bytes   int
	loading map[int]bool
	due     time.Time
	stop    func()
}

type mediaShot struct {
	bitmap *ui.Bitmap
	box    image.Rectangle
	delay  time.Duration
	err    string
}

func newMediaPlayer(a *App, ani *presenter.MediaANI) *mediaPlayer {
	return &mediaPlayer{
		MediaANI: ani, a: a, frame: ui.NewSignal(0), shot: ui.NewSignal[*mediaShot](nil), playing: ui.NewSignal(false),
		shots: map[int]*mediaShot{}, loading: map[int]bool{}, stop: func() {},
	}
}

func (pl *mediaPlayer) show(frame int) {
	if frame < 0 || frame >= len(pl.Frames) {
		return
	}
	pl.want = frame
	shot := pl.shots[frame]
	if shot == nil {
		pl.load(frame)
		return
	}
	pl.frame.Set(frame)
	pl.shot.Set(shot)
	if pl.playing.Peek() {
		pl.schedule(shot)
	}
}

func (pl *mediaPlayer) load(frame int) {
	if pl.loading[frame] {
		return
	}
	pl.loading[frame] = true
	pl.a.bg(func() func() {
		shot, size := &mediaShot{delay: domain.ANIDefaultDelayMs * time.Millisecond}, 0
		if ms := pl.Frames[frame].DelayMs; ms > 0 {
			shot.delay = time.Duration(ms) * time.Millisecond
		}
		if r, err := pl.Render(frame); err != nil {
			shot.err = err.Error()
		} else if pl.Frames[frame].ImagePath != "" {
			shot.box, shot.bitmap, size = r.Bounds(), ui.NewBitmap(r.Image).Pixelated(), len(r.Image.Pix)
		}
		return func() {
			delete(pl.loading, frame)
			if pl.bytes+size > mediaCacheBytes {
				pl.shots, pl.bytes = map[int]*mediaShot{}, 0
			}
			pl.shots[frame] = shot
			pl.bytes += size
			if pl.want == frame {
				pl.show(frame)
			}
		}
	})
}

func (pl *mediaPlayer) next() (int, bool) {
	if n := pl.want + 1; n < len(pl.Frames) {
		return n, true
	}
	return 0, pl.a.media.repeat.Peek()
}

func (pl *mediaPlayer) schedule(shot *mediaShot) {
	pl.stop()
	if next, more := pl.next(); more && pl.shots[next] == nil {
		pl.load(next)
	}
	now := pl.a.c.Now()
	wait := time.Duration(float64(shot.delay) / mediaSpeeds[pl.a.media.speed.Peek()])
	if pl.due = pl.due.Add(wait); pl.due.Before(now) {
		pl.due = now.Add(wait)
	}
	pl.stop = pl.a.c.After(pl.due.Sub(now), func() {
		if next, more := pl.next(); more {
			pl.show(next)
		} else {
			pl.pause()
		}
	})
}

func (pl *mediaPlayer) play() {
	if len(pl.Frames) < 2 || pl.playing.Peek() {
		return
	}
	pl.playing.Set(true)
	pl.due = pl.a.c.Now()
	if pl.want == len(pl.Frames)-1 {
		pl.show(0)
	} else {
		pl.show(pl.want)
	}
}

func (pl *mediaPlayer) pause() {
	pl.stop()
	pl.stop = func() {}
	pl.playing.Set(false)
	pl.want = pl.frame.Peek()
}

func (pl *mediaPlayer) step(by int) {
	at := pl.want
	pl.pause()
	if n := len(pl.Frames); n > 0 {
		pl.show((at + by + n) % n)
	}
}

func (pl *mediaPlayer) area() image.Rectangle {
	if pl.Bounds.Empty() {
		return image.Rect(-60, -60, 60, 60)
	}
	return pl.Bounds
}

func (a *App) mediaView() {
	m := &a.media
	ui.Watch(m.tab.Get, func(int, int) { a.mediaLoad() })
	ui.Row().Style(stToolbar).Children(func() {
		ui.Segmented(m.tab, "NPK 贴图浏览", "ANI 动画浏览").Label("素材类型")
		ui.Text(func() string {
			if m.tab.Get() == mediaAnim {
				return "PVF 中的 .ani 动画，用客户端贴图还原播放"
			}
			if in := a.info.Get(); in.ClientLoaded {
				return in.ClientDir
			}
			return ""
		}).Style(s.Grow(1), stOneLine, stSmall)
	})
	ui.DynamicOn(m.tab.Get, func(tab int) {
		ui.Column().Style(stGrow).Children(func() {
			if tab == mediaAnim {
				a.mediaANIPage()
			} else {
				a.npkPage()
			}
		})
	})
}

func (a *App) npkPage() {
	m := &a.media
	ui.Show(func() bool { return a.info.Get().ClientLoaded }, func() {
		a.afterTyping(m.npkQuery, func() { m.npkLimit = pageRows; a.npkSearch() })
		ui.Watch(m.npkSel.Get, func(p, _ string) { a.npkOpen(p) })
		ui.Split(m.width, a.npkList, a.npkPane).Reset(560).Label("调整贴图列表宽度").
			Limits(ui.SplitLimits{FirstMin: 380, SecondMin: 460}).Style(stFill)
	}, func() {
		emptyState("还没有客户端贴图", "选择客户端目录或其中的 ImagePacks2，即可浏览全部 NPK / IMG 贴图，并为物品和动画显示画面。目录只读，不会被改动。", func() {
			ui.PrimaryButton("选择客户端 ImagePacks2 目录").OnClick(a.chooseClient)
		})
	})
}

func (a *App) npkList() {
	m := &a.media
	ui.Column().Style(stFill, s.Background(colBar)).Children(func() {
		mediaSearchBar(m.npkQuery, "IMG 路径或 NPK 文件名，空格分隔关键字", "筛选贴图", m.cataloging.Get)
		table := ui.Table(m.npkRows, func(r presenter.NPKImageRow) string { return r.Path }, []ui.TableColumn{
			{Title: "IMG 路径", MinWidth: 180}, {Title: "所属 NPK", Width: 190}, {Title: "大小", Width: 80, Align: s.End},
		}, func(r presenter.NPKImageRow, col int) {
			switch col {
			case 0:
				ui.Text(strings.TrimPrefix(r.Path, "sprite/")).Style(stOneLine).Tooltip(r.Path)
			case 1:
				ui.Text(r.NPK).Style(stOneLine, stSmall).Tooltip(r.NPK)
			case 2:
				ui.Text(mediaBytes(r.Size)).Style(stSmall, s.NoWrap(true))
			}
		}).Select(m.npkSel).RowHeight(28).RowLabel(func(r presenter.NPKImageRow) string { return r.Path }).Label("贴图列表").Style(stGrow)
		table.Rows.SelectionColor(colSelected).SelectionTextColor(s.Palette.Text)
		mediaFooter("张贴图", func() int { return len(m.npkRows.Get()) }, m.npkTotal.Get, m.cataloging.Get,
			func() { m.npkLimit *= 4; a.npkSearch() })
	})
}

func (a *App) npkPane() {
	m := &a.media
	ui.DynamicOn(m.npkCur.Get, func(d *npkDoc) {
		if d == nil {
			ui.Show(func() bool { return m.npkErr.Get() != "" }, func() {
				ui.Column().Style(stFill, s.Align(s.Center), s.Justify(s.Center), s.Padding(24)).Children(func() {
					ui.Text(m.npkErr).Style(stMuted, s.TextAlign(s.Center), s.LineHeight(1.6)).Selectable()
				})
			}, func() {
				emptyState("选择左侧的贴图", "画面、帧列表和像素格式会显示在这里。", nil)
			})
			return
		}
		ui.Column().Style(stFill).Children(func() {
			ui.Row().Style(stToolbar).Children(func() {
				ui.Text(d.Path).Style(s.Grow(1), stOneLine, s.FontWeight(s.Semibold)).Tooltip(d.Path).Selectable()
				ui.Button("导出当前帧 PNG").Style(s.NoShrink(true)).OnClick(func() { a.npkExport(d) }).
					Disabled(func() bool { return d.bitmap.Get() == nil })
			})
			a.npkFacts(d)
			ui.Row().Style(stToolbar, s.BorderWidth(1, 0), s.Wrap(true)).Children(func() {
				ui.Button("上一帧").Disabled(func() bool { return d.frame.Get() == 0 }).
					OnClick(func() { a.npkShow(d, d.frame.Peek()-1) })
				ui.TextInput(d.number).OnSubmit(func() {
					if n, err := strconv.Atoi(strings.TrimSpace(d.number.Peek())); err == nil {
						a.npkShow(d, n)
					} else {
						d.number.Set(strconv.Itoa(d.frame.Peek()))
					}
				}).Label("帧序号").Style(s.Width(64))
				ui.Text(fmt.Sprintf("/ %d", max(len(d.Frames)-1, 0))).Style(stMuted, s.NoWrap(true))
				ui.Button("下一帧").Disabled(func() bool { return d.frame.Get() >= len(d.Frames)-1 }).
					OnClick(func() { a.npkShow(d, d.frame.Peek()+1) })
				ui.Spacer()
				a.mediaStageControls()
			})
			ui.Show(func() bool { return d.err.Get() != "" }, func() {
				ui.Text(d.err).Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(8, 12), s.TextColor(s.Palette.Danger)).Selectable()
			})
			a.mediaStage("贴图画面", func() (int, int) {
				if b := d.bitmap.Get(); b != nil {
					return b.Size()
				}
				return 0, 0
			}, func(p *ui.Painter, box ui.Rect, _ float32) {
				if b := d.bitmap.Peek(); b != nil {
					p.Image(b, box, ui.FillBox)
				}
			}, func() { d.bitmap.Get() })
		})
	})
}

func (a *App) npkFacts(d *npkDoc) {
	ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(20), s.Padding(8, 12), s.Wrap(true)).Children(func() {
		mediaFact("NPK", d.NPK)
		mediaFact("IMG 版本", "v"+strconv.Itoa(d.Version))
		mediaFact("帧数", strconv.Itoa(len(d.Frames)))
		mediaFact("大小", mediaBytes(d.Size))
		if d.Palettes > 0 {
			mediaFact("调色板", strconv.Itoa(d.Palettes))
		}
		if len(d.Frames) == 0 {
			return
		}
		mediaFact("尺寸", func() string {
			f := d.Frames[d.frame.Get()]
			return fmt.Sprintf("%d × %d", f.Width, f.Height)
		})
		mediaFact("画布", func() string {
			f := d.Frames[d.frame.Get()]
			return fmt.Sprintf("%d × %d，偏移 (%d, %d)", f.CanvasWidth, f.CanvasHeight, f.X, f.Y)
		})
		mediaFact("像素格式", func() string {
			f := d.Frames[d.frame.Get()]
			if f.IsLink {
				return fmt.Sprintf("%s（链接到第 %d 帧）", f.ColorFormat, f.LinkTarget)
			}
			return f.ColorFormat.String()
		})
	})
}

func (a *App) mediaANIPage() {
	m := &a.media
	ui.OnCleanup(m.stopPlaying)
	ui.Show(func() bool { return a.info.Get().FileCount > 0 }, func() {
		a.afterTyping(m.aniQuery, func() { m.aniLimit = pageRows; a.mediaANISearch() })
		ui.Watch(m.aniSel.Get, func(p, _ string) { a.mediaANIOpen(p) })
		ui.Split(m.width, a.mediaANIList, a.mediaANIPane).Reset(560).Label("调整动画列表宽度").
			Limits(ui.SplitLimits{FirstMin: 320, SecondMin: 520}).Style(stFill)
	}, func() {
		emptyState("还没有打开 PVF", "打开 PVF 后，可以在这里查找并播放其中的 .ani 动画。", func() {
			ui.PrimaryButton("选择 Script.pvf").OnClick(a.choosePVF)
		})
	})
}

func (a *App) mediaANIList() {
	m := &a.media
	ui.Column().Style(stFill, s.Background(colBar)).Children(func() {
		mediaSearchBar(m.aniQuery, "动画路径，空格分隔关键字", "筛选动画", m.aniBusy.Get)
		table := ui.Table(m.aniRows, func(r presenter.MediaANIRow) string { return r.Path }, []ui.TableColumn{
			{Title: "动画", MinWidth: 130}, {Title: "目录", MinWidth: 160}, {Title: "大小", Width: 72, Align: s.End},
		}, func(r presenter.MediaANIRow, col int) {
			switch col {
			case 0:
				ui.Text(path.Base(r.Path)).Style(stOneLine).Tooltip(r.Path)
			case 1:
				ui.Text(path.Dir(r.Path)).Style(stOneLine, stSmall).Tooltip(r.Path)
			case 2:
				ui.Text(mediaBytes(int64(r.Size))).Style(stSmall, s.NoWrap(true))
			}
		}).Select(m.aniSel).RowHeight(28).RowLabel(func(r presenter.MediaANIRow) string { return r.Path }).Label("动画列表").Style(stGrow)
		table.Rows.SelectionColor(colSelected).SelectionTextColor(s.Palette.Text)
		mediaFooter("个动画", func() int { return len(m.aniRows.Get()) }, m.aniTotal.Get, m.aniBusy.Get,
			func() { m.aniLimit *= 4; a.mediaANISearch() })
	})
}

func (a *App) mediaANIPane() {
	m := &a.media
	ui.DynamicOn(m.aniCur.Get, func(pl *mediaPlayer) {
		if pl == nil {
			ui.Show(func() bool { return m.aniErr.Get() != "" }, func() {
				ui.Column().Style(stFill, s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.Padding(24)).Children(func() {
					ui.Text(m.aniErr).Style(stMuted, s.TextAlign(s.Center), s.LineHeight(1.6)).Selectable()
					ui.Button("在浏览页打开").OnClick(func() { a.jumpToBrowsePath(m.aniSel.Peek()) })
				})
			}, func() {
				emptyState("选择左侧的动画", "可以逐帧查看或播放，并核对每帧引用的贴图。", nil)
			})
			return
		}
		none := len(pl.Frames) == 0
		ui.Column().Style(stFill).Children(func() {
			ui.Row().Style(stToolbar).Children(func() {
				ui.Text(pl.Path).Style(s.Grow(1), stOneLine, s.FontWeight(s.Semibold)).Tooltip(pl.Path).Selectable()
				ui.Button("在浏览页打开").Style(s.NoShrink(true)).OnClick(func() { a.jumpToBrowsePath(pl.Path) })
			})
			if !pl.HasClient {
				ui.Row().Style(stToolbar, s.Background(colCard)).Children(func() {
					ui.Text("未配置客户端贴图，只能查看帧数据，不能显示画面。").Style(s.Grow(1), stMuted)
					ui.Button("选择客户端 ImagePacks2 目录").OnClick(a.chooseClient).Style(s.NoShrink(true))
				})
			}
			ui.Row().Style(stToolbar, s.Wrap(true)).Children(func() {
				ui.Show(pl.playing, func() {
					ui.PrimaryButton("暂停").OnClick(pl.pause)
				}, func() {
					ui.PrimaryButton("播放").OnClick(pl.play).Disabled(len(pl.Frames) < 2)
				})
				ui.Button("上一帧").OnClick(func() { pl.step(-1) }).Disabled(none)
				ui.Button("下一帧").OnClick(func() { pl.step(1) }).Disabled(none)
				ui.Segmented(m.speed, "0.5x", "1x", "2x").Label("播放速度")
				ui.Checkbox(m.repeat, "循环播放")
				ui.Spacer()
				a.mediaStageControls()
			})
			a.mediaStage("动画画面", func() (int, int) { r := pl.area(); return r.Dx(), r.Dy() },
				func(p *ui.Painter, box ui.Rect, zoom float32) {
					shot := pl.shot.Peek()
					if shot == nil || shot.bitmap == nil {
						return
					}
					at := shot.box.Sub(pl.area().Min)
					p.Image(shot.bitmap, ui.Rect{
						X: box.X + float32(at.Min.X)*zoom, Y: box.Y + float32(at.Min.Y)*zoom,
						W: float32(at.Dx()) * zoom, H: float32(at.Dy()) * zoom,
					}, ui.FillBox)
				}, func() { pl.shot.Get() })
			a.mediaANIDetails(pl)
		})
	})
}

func (a *App) mediaANIDetails(pl *mediaPlayer) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Percent(38)), s.MinHeight(0), s.NoShrink(true), s.Background(colBar),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(20), s.Padding(8, 12), s.Wrap(true)).Children(func() {
			if len(pl.Frames) == 0 {
				mediaFact("帧", "没有帧")
				return
			}
			cur := func() domain.ANIFrame { return pl.Frames[pl.frame.Get()] }
			mediaFact("帧", func() string { return fmt.Sprintf("%d / %d", pl.frame.Get()+1, len(pl.Frames)) })
			mediaFact("延时", func() string {
				if d := cur().DelayMs; d > 0 {
					return fmt.Sprintf("%d ms", d)
				}
				return fmt.Sprintf("未设置（按 %d ms）", domain.ANIDefaultDelayMs)
			})
			mediaFact("偏移", func() string { f := cur(); return fmt.Sprintf("(%d, %d)", f.PosX, f.PosY) })
			mediaFact("效果", func() string { return cmp.Or(mediaANIEffects(cur()), "无") })
			mediaFact("循环", map[bool]string{true: "是", false: "否"}[pl.Loop])
			mediaFact("画面范围", fmt.Sprintf("%d × %d", pl.Bounds.Dx(), pl.Bounds.Dy()))
			mediaFact("[IMAGE]", func() string {
				f := cur()
				if f.ImagePath == "" {
					return "空"
				}
				return fmt.Sprintf("%s　第 %d 帧", f.ImagePath, f.ImageIndex)
			})
		})
		problem := func() string {
			if sh := pl.shot.Get(); pl.HasClient && sh != nil {
				return sh.err
			}
			return ""
		}
		ui.Show(func() bool { return problem() != "" }, func() {
			ui.Text(problem).Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(0, 12, 8, 12), s.TextColor(s.Palette.Warning)).Selectable()
		})
		ui.ScrollView().Label("ANI 文本").Style(stGrow, s.Background(colCard), s.Padding(8, 12)).Children(func() {
			const most = 60000
			text := strings.ReplaceAll(pl.Text, "\r\n", "\n")
			if len(text) > most {
				text = strings.ToValidUTF8(text[:most], "") + "\n… 其余内容未显示"
			}
			ui.Text(text).Style(stMono, s.LineHeight(1.5), s.Width(s.Fill)).Selectable()
		})
	})
}

func mediaANIEffects(f domain.ANIFrame) string {
	var out []string
	if f.ScaleX != 1 || f.ScaleY != 1 {
		out = append(out, fmt.Sprintf("缩放 %.2f × %.2f", f.ScaleX, f.ScaleY))
	}
	if f.RotateDeg != 0 {
		out = append(out, fmt.Sprintf("旋转 %.0f°", f.RotateDeg))
	}
	if f.RGBA != [4]uint8{255, 255, 255, 255} {
		out = append(out, fmt.Sprintf("RGBA %d,%d,%d,%d", f.RGBA[0], f.RGBA[1], f.RGBA[2], f.RGBA[3]))
	}
	for _, v := range []string{f.GraphicEffect, f.FlipType} {
		if v != "" && v != "NONE" {
			out = append(out, v)
		}
	}
	return strings.Join(out, "，")
}

func (a *App) mediaStageControls() {
	ui.Segmented(a.media.zoom, "1x", "2x", "4x").Label("缩放")
	ui.Segmented(a.media.backdrop, "深色", "棋盘格", "浅色").Label("背景")
}

func (a *App) mediaStage(label string, size func() (w, h int), paint func(p *ui.Painter, box ui.Rect, zoom float32), follow func()) {
	m := &a.media
	zoom := func() float32 { return float32(mediaZooms[m.zoom.Get()]) }
	ui.ScrollView().Style(stGrow, s.Overflow(s.ScrollBoth), s.Background(colCard)).Children(func() {
		ui.Column().Style(s.MinWidth(s.Fill), s.MinHeight(s.Fill), s.NoShrink(true), s.Padding(20), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			el := ui.Box().Label(label).Role(ui.RoleImage).Style(s.NoShrink(true),
				s.Width(func() float32 { w, _ := size(); return float32(w) * zoom() }),
				s.Height(func() float32 { _, h := size(); return float32(h) * zoom() }))
			el.Draw(func(p *ui.Painter, box ui.Rect) {
				mediaBackdrop(p, box, m.backdrop.Peek())
				p.Clip(box, 0, func() { paint(p, box, float32(mediaZooms[m.zoom.Peek()])) })
			})
			ui.Effect(func() {
				follow()
				m.backdrop.Get()
				el.Repaint()
			})
		})
	})
}

func mediaBackdrop(p *ui.Painter, box ui.Rect, kind int) {
	const cell = 8
	switch kind {
	case 0:
		p.Fill(box, s.Hex("#07080B"), 0)
	case 2:
		p.Fill(box, s.Hex("#E9EBEF"), 0)
	default:
		p.Fill(box, s.Hex("#3A3F4B"), 0)
		p.Clip(box, 0, func() {
			view := p.Visible()
			fromX, toX := max(0, int((view.X-box.X)/cell)), min(int(box.W/cell), int((view.X+view.W-box.X)/cell))
			fromY, toY := max(0, int((view.Y-box.Y)/cell)), min(int(box.H/cell), int((view.Y+view.H-box.Y)/cell))
			for y := fromY; y <= toY; y++ {
				for x := fromX; x <= toX; x++ {
					if (x+y)%2 == 0 {
						p.Fill(ui.Rect{X: box.X + float32(x*cell), Y: box.Y + float32(y*cell), W: cell, H: cell}, s.Hex("#2B2F39"), 0)
					}
				}
			}
		})
	}
}

func mediaSearchBar(query *ui.Signal[string], hint, label string, busy func() bool) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Padding(8), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		ui.SearchField(query).Placeholder(hint).Label(label).Style(s.Grow(1), s.MinWidth(0))
		ui.Show(busy, func() { ui.Spinner().Style(s.Width(14), s.Height(14)) })
	})
}

func mediaFooter(unit string, shown, total func() int, busy func() bool, more func()) {
	ui.Row().Style(s.Width(s.Fill), s.Height(34), s.NoShrink(true), s.Padding(0, 10), s.Gap(8), s.Align(s.Center),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
		ui.Text(func() string {
			n, all := shown(), total()
			switch {
			case all == 0 && busy != nil && busy():
				return "正在读取…"
			case all == 0:
				return "没有符合条件的内容"
			case n < all:
				return fmt.Sprintf("已列出 %s / %s %s", thousands(n), thousands(all), unit)
			}
			return thousands(all) + " " + unit
		}).Style(stSmall, s.Grow(1), stOneLine)
		ui.Show(func() bool { return shown() < total() }, func() {
			ui.Button("加载更多").OnClick(more).Style(s.Padding(2, 8), s.FontSize(12))
		})
	})
}

func mediaFact[V ui.StringValue](name string, value V) {
	ui.Row().Style(s.Gap(6), s.MinWidth(0)).Children(func() {
		ui.Text(name).Style(stMuted, s.NoWrap(true), s.NoShrink(true))
		ui.Text(value).Style(s.MinWidth(0)).Selectable()
	})
}

func mediaBytes(n int64) string {
	switch v := float64(n); {
	case n < 0:
		return "−" + mediaBytes(-n)
	case n < 1<<10:
		return fmt.Sprintf("%d B", n)
	case n < 1<<20:
		return fmt.Sprintf("%.1f KB", v/(1<<10))
	case n < 1<<30:
		return fmt.Sprintf("%.1f MB", v/(1<<20))
	default:
		return fmt.Sprintf("%.2f GB", v/(1<<30))
	}
}
