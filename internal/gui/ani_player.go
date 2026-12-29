package gui

import (
	"fmt"
	"image"
	"math"
	"path"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"pvfforge/internal/domain"
	"pvfforge/internal/presenter"
)

const aniCachePixels = 24 << 20

const aniMinDelay = 10 * time.Millisecond

var aniSpeedPercent = []int64{50, 100, 200}

var (
	colANIDamage = s.Hex("#5AA7FF")
	colANIAttack = s.Hex("#FF6B6B")
	colANIOrigin = s.Hex("#7CFF9B")
)

type docAniPlayer struct {
	a    *App
	file string
	seq  int

	view    *ui.Signal[*presenter.ANIView]
	err     *ui.Signal[string]
	frame   *ui.Signal[int]
	shot    *ui.Signal[*aniShot]
	playing *ui.Signal[bool]
	loop    *ui.Signal[bool]
	origin  *ui.Signal[bool]
	boxes   *ui.Signal[bool]
	speed   *ui.Signal[int]

	shots *aniShots
	world image.Rectangle
	run   *aniRun
}

type aniRun struct {
	stop  chan struct{}
	speed atomic.Int64
	loop  atomic.Bool
}

type aniShot struct {
	frame  int
	img    *image.NRGBA
	bitmap *ui.Bitmap
	at     image.Point
	note   string
}

type aniShots struct {
	mu     sync.Mutex
	m      map[int]*aniShot
	pixels int
}

func (c *aniShots) get(frame int) *aniShot {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.m[frame]
}

func (c *aniShots) put(shot *aniShot) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m[shot.frame] != nil {
		return
	}
	size := 0
	if shot.img != nil {
		size = shot.img.Rect.Dx() * shot.img.Rect.Dy()
	}
	if c.m == nil || c.pixels+size > aniCachePixels {
		c.m, c.pixels = map[int]*aniShot{}, 0
	}
	c.m[shot.frame] = shot
	c.pixels += size
}

func newDocAniPlayer(a *App, file string) *docAniPlayer {
	return &docAniPlayer{
		a: a, file: file, shots: &aniShots{},
		view: ui.NewSignal[*presenter.ANIView](nil), err: ui.NewSignal(""), frame: ui.NewSignal(0), shot: ui.NewSignal[*aniShot](nil),
		playing: ui.NewSignal(false), loop: ui.NewSignal(true), origin: ui.NewSignal(true), boxes: ui.NewSignal(false),
		speed: ui.NewSignal(1),
	}
}

func (pl *docAniPlayer) load() {
	pl.loadWith(false)
}

func (pl *docAniPlayer) loadFile(file string) {
	wasPlaying := pl.playing.Peek()
	pl.pause()
	pl.file = file
	pl.frame.Set(0)
	pl.loadWith(wasPlaying)
}

func (pl *docAniPlayer) loadWith(autoPlay bool) {
	pl.pause()
	pl.seq++
	seq, p, file := pl.seq, pl.a.p, pl.file
	pl.a.bg(func() func() {
		v, err := p.LoadANI(file)
		var world image.Rectangle
		if err == nil {
			world = aniWorld(v)
		}
		return func() {
			if seq != pl.seq {
				return
			}
			if err != nil {
				pl.err.Set(err.Error())
				pl.view.Set(nil)
				return
			}
			pl.err.Set("")
			if pl.view.Peek() == nil {
				pl.loop.Set(v.Anim.Loop)
			}
			pl.shots, pl.world = &aniShots{}, world
			pl.shot.Set(nil)
			pl.view.Set(v)
			pl.show(min(pl.frame.Peek(), max(len(v.Anim.Frames)-1, 0)))
			if autoPlay && len(v.Anim.Frames) >= 2 {
				pl.play()
			}
		}
	})
}

func aniBoxRect(b domain.ANIBox) image.Rectangle {
	y := int(b[1]) + int(b[4])/2 - int(b[2])
	return image.Rect(int(b[0]), y-int(b[5]), int(b[0])+int(b[3]), y)
}

func aniWorld(v *presenter.ANIView) image.Rectangle {
	out := v.Bounds.Union(image.Rect(-8, -8, 8, 8))
	for _, f := range v.Anim.Frames {
		for _, b := range append(f.DamageBox[:len(f.DamageBox):len(f.DamageBox)], f.AttackBox...) {
			out = out.Union(aniBoxRect(b))
		}
	}
	return out
}

func drawANIShot(p *presenter.Presenter, v *presenter.ANIView, frame int) *aniShot {
	anim := v.Anim
	shot := &aniShot{frame: frame}
	r, err := p.RenderANIFrame(anim, frame)
	switch {
	case !v.HasClient:
	case err != nil:
		shot.note = err.Error()
	case anim.Frames[frame].ImagePath == "":
		shot.note = "空帧"
	default:
		shot.img, shot.at = r.Image, image.Pt(r.OffsetX, r.OffsetY)
	}
	return shot
}

func (pl *docAniPlayer) show(frame int) {
	v := pl.view.Peek()
	if v == nil || frame < 0 || frame >= len(v.Anim.Frames) {
		return
	}
	pl.frame.Set(frame)
	shots := pl.shots
	if shot := shots.get(frame); shot != nil {
		pl.present(shot)
		return
	}
	pl.a.bg(func() func() {
		shot := drawANIShot(pl.a.p, v, frame)
		shots.put(shot)
		return func() {
			if pl.shots == shots && pl.frame.Peek() == frame {
				pl.present(shot)
			}
		}
	})
}

func (pl *docAniPlayer) present(shot *aniShot) {
	if shot.bitmap == nil && shot.img != nil {
		shot.bitmap = ui.NewBitmap(shot.img).Pixelated()
	}
	pl.shot.Set(shot)
}

func (pl *docAniPlayer) step(by int) {
	pl.pause()
	if v := pl.view.Peek(); v != nil && len(v.Anim.Frames) > 0 {
		n := len(v.Anim.Frames)
		pl.show(((pl.frame.Peek()+by)%n + n) % n)
	}
}

func aniDelay(f domain.ANIFrame) time.Duration {
	ms := f.DelayMs
	if ms <= 0 {
		ms = domain.ANIDefaultDelayMs
	}
	return max(time.Duration(ms)*time.Millisecond, aniMinDelay)
}

func (pl *docAniPlayer) play() {
	v := pl.view.Peek()
	if v == nil || len(v.Anim.Frames) < 2 || pl.run != nil {
		return
	}
	if pl.frame.Peek() == len(v.Anim.Frames)-1 && !pl.loop.Peek() {
		pl.show(0)
	}
	run := &aniRun{stop: make(chan struct{})}
	run.speed.Store(aniSpeedPercent[pl.speed.Peek()])
	run.loop.Store(pl.loop.Peek())
	pl.run = run
	pl.playing.Set(true)

	p, c, anim, shots, at := pl.a.p, pl.a.c, v.Anim, pl.shots, pl.frame.Peek()
	post := func(fn func()) {
		c.Post(func() {
			if pl.run == run {
				fn()
			}
		})
	}
	go func() {
		defer func() {
			if r := recover(); r != nil {
				post(func() {
					pl.pause()
					pl.a.fail("动画播放中断", fmt.Errorf("%v", r))
				})
			}
		}()
		due := time.Now()
		for {
			next := at + 1
			var shot *aniShot
			if next == len(anim.Frames) {
				next = 0
			}
			ends := next == 0 && !run.loop.Load()
			if !ends {
				if shot = shots.get(next); shot == nil {
					shot = drawANIShot(p, v, next)
					shots.put(shot)
				}
			}
			due = due.Add(aniDelay(anim.Frames[at]) * 100 / time.Duration(run.speed.Load()))
			wait := time.Until(due)
			if wait < 0 {
				due, wait = time.Now(), 0
			}
			timer := time.NewTimer(wait)
			select {
			case <-run.stop:
				timer.Stop()
				return
			case <-timer.C:
			}
			if ends {
				post(pl.pause)
				return
			}
			post(func() {
				pl.frame.Set(next)
				pl.present(shot)
			})
			at = next
		}
	}()
}

func (pl *docAniPlayer) pause() {
	if pl.run != nil {
		close(pl.run.stop)
		pl.run = nil
		pl.playing.Set(false)
	}
}

func (pl *docAniPlayer) tab() {
	ui.OnCleanup(pl.pause)
	ui.DynamicOn(func() string { return pl.err.Get() }, func(msg string) {
		if msg != "" {
			emptyState("无法播放这个动画", msg, func() {
				ui.Button("打开代码视图").OnClick(func() { pl.a.browse.tab.Set(tabCode) })
			})
		}
	})
	ui.DynamicOn(pl.view.Get, func(v *presenter.ANIView) {
		if v == nil {
			ui.Show(func() bool { return pl.err.Get() == "" }, func() {
				ui.Column().Style(stFill, s.Align(s.Center), s.Justify(s.Center)).Children(func() { ui.Spinner() })
			})
			return
		}
		ui.Column().Style(stGrow).Label("ANI 播放器").Children(func() {
			if v.Note != "" {
				editorBanner(v.Note, s.Palette.Warning, nil)
			}
			pl.stage()
			pl.controls(v)
			pl.table(v)
		})
	})
}

func (pl *docAniPlayer) stage() {
	pl.stageWith(0)
}

func (pl *docAniPlayer) inlineStage(height float32) {
	pl.stageWith(height)
}

func (pl *docAniPlayer) stageWith(height float32) {
	var ground *ui.Canvas
	attrs := []s.Attr{s.Overflow(s.Clip)}
	if height > 0 {
		attrs = append(attrs, s.Width(s.Fill), s.Height(height), s.NoShrink(true), s.Radius(4),
			s.BorderWidth(1), s.BorderColor(colCardLine))
	} else {
		attrs = append(attrs, stGrow, s.MinHeight(140))
	}
	el := ui.Box().Label("动画画面").Style(attrs...)
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W < 1 || r.H < 1 {
			return
		}

		k := p.Scale()
		w, h := int(math.Ceil(float64(r.W*k))), int(math.Ceil(float64(r.H*k)))
		stale := ground == nil
		if !stale {
			gw, gh := ground.Size()
			stale = gw != w || gh != h
		}
		if stale {
			ground = ui.NewCanvas(w, h)
			ground.Draw(p, func(cp *ui.Painter) {
				cp.Fill(ui.Rect{W: float32(w), H: float32(h)}, s.Hex("#0B0D12"), 0)
				cell := 12 * k
				for y := 0; float32(y)*cell < float32(h); y++ {
					for x := y % 2; float32(x)*cell < float32(w); x += 2 {
						cp.Fill(ui.Rect{X: float32(x) * cell, Y: float32(y) * cell, W: cell, H: cell}, s.Hex("#14171F"), 0)
					}
				}
			})
		}
		p.Image(ground.Bitmap(), r, ui.FillBox)

		world, pad := pl.world, float32(16)
		zoom := min((r.W-2*pad)/float32(max(world.Dx(), 1)), (r.H-2*pad)/float32(max(world.Dy(), 1)))
		if zoom >= 1 {
			zoom = float32(math.Floor(float64(min(zoom, 4))))
		}
		zoom = max(zoom, 0.02)
		ax := r.X + r.W/2 - (float32(world.Min.X)+float32(world.Dx())/2)*zoom
		ay := r.Y + r.H/2 - (float32(world.Min.Y)+float32(world.Dy())/2)*zoom
		place := func(b image.Rectangle) ui.Rect {
			return ui.Rect{X: ax + float32(b.Min.X)*zoom, Y: ay + float32(b.Min.Y)*zoom, W: float32(b.Dx()) * zoom, H: float32(b.Dy()) * zoom}
		}
		shot := pl.shot.Peek()
		if shot != nil && shot.bitmap != nil {
			p.Image(shot.bitmap, place(image.Rectangle{Max: shot.img.Rect.Size()}.Add(shot.at)), ui.FillBox)
		}
		if pl.origin.Peek() {
			p.Line(ax-14, ay, ax+14, ay, 1, colANIOrigin)
			p.Line(ax, ay-14, ax, ay+14, 1, colANIOrigin)
		}
		if v := pl.view.Peek(); pl.boxes.Peek() && v != nil && pl.frame.Peek() < len(v.Anim.Frames) {
			f := v.Anim.Frames[pl.frame.Peek()]
			draw := func(boxes []domain.ANIBox, c s.Color) {
				for _, b := range boxes {
					at := place(aniBoxRect(b))
					p.Fill(at, c.Alpha(0.14), 0)
					p.Border(at, c, 1, 0)
				}
			}
			draw(f.DamageBox, colANIDamage)
			draw(f.AttackBox, colANIAttack)
		}
		if shot != nil && shot.note != "" {
			t := p.ShapeText(shot.note, s.Of(s.FontSize(12)), r.W-24)
			p.Text(t, r.X+12, r.Y+10, s.Palette.TextMuted)
		}
	})
	type look struct {
		shot          *aniShot
		frame         int
		origin, boxes bool
	}
	ui.Watch(func() look { return look{pl.shot.Get(), pl.frame.Get(), pl.origin.Get(), pl.boxes.Get()} },
		func(look, look) { el.Repaint() })
}

func (pl *docAniPlayer) controls(v *presenter.ANIView) {
	n := len(v.Anim.Frames)
	ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(8, 12), s.Gap(8), s.Align(s.Center), s.Wrap(true),
		s.BorderWidth(1, 0, 1, 0), s.BorderColor(s.Palette.Border)).Children(func() {
		ui.Button("上一帧").Disabled(n < 2).OnClick(func() { pl.step(-1) })
		ui.PrimaryButton(func() string {
			if pl.playing.Get() {
				return "暂停"
			}
			return "播放"
		}).Disabled(n < 2).Style(s.MinWidth(64)).OnClick(func() {
			if pl.playing.Peek() {
				pl.pause()
			} else {
				pl.play()
			}
		})
		ui.Button("下一帧").Disabled(n < 2).OnClick(func() { pl.step(1) })
		ui.Text(func() string {
			i := pl.frame.Get()
			if i >= n {
				return "没有帧"
			}
			return fmt.Sprintf("%d / %d · %dms", i+1, n, aniDelay(v.Anim.Frames[i]).Milliseconds())
		}).Label("当前帧").Style(s.FontWeight(s.Semibold), s.NoWrap(true), s.MinWidth(110))
		ui.Segmented(pl.speed, "0.5x", "1x", "2x").Label("播放速度")
		ui.Checkbox(pl.loop, "循环播放")
		ui.Checkbox(pl.origin, "原点")
		ui.Checkbox(pl.boxes, "判定框")
		if v.Anim.Loop {
			tag("循环动画", s.Hex("#58C08A")).Tooltip("文件中的 [LOOP] 为 1")
		} else {
			tag("单次动画", s.Hex("#949CAF")).Tooltip("文件没有启用 [LOOP]")
		}
		if loss := v.Anim.TextLoss(); loss != "" {
			tag("二进制 ANI · 只读", s.Hex("#E9B04A")).Tooltip("代码视图的文本不能完整表达这个文件，仅供查看：" + loss)
		} else if v.Anim.RawIsBinary {
			tag("二进制 ANI", s.Hex("#949CAF")).Tooltip("代码视图显示解码后的文本，保存时会重新编码为二进制 ANI")
		}
		if v.Anim.Width > 0 {
			ui.Text(fmt.Sprintf("画面 %d × %d", v.Anim.Width, v.Anim.Height)).Style(stSmall, s.NoWrap(true))
		}
		ui.Show(pl.boxes, func() {
			tag("受击框", colANIDamage)
			tag("攻击框", colANIAttack)
		})
	})

	ui.Watch(pl.speed.Get, func(i, _ int) {
		if pl.run != nil {
			pl.run.speed.Store(aniSpeedPercent[i])
		}
	})
	ui.Watch(pl.loop.Get, func(on, _ bool) {
		if pl.run != nil {
			pl.run.loop.Store(on)
		}
	})
}

func (pl *docAniPlayer) table(v *presenter.ANIView) {
	frames := v.Anim.Frames
	rows := make([]int, len(frames))
	for i := range rows {
		rows[i] = i
	}
	sel := ui.NewSignal(pl.frame.Peek())
	ui.Watch(sel.Get, func(i, _ int) {
		if i != pl.frame.Peek() {
			pl.pause()
			pl.show(i)
		}
	})
	table := ui.Table(rows, func(i int) int { return i }, []ui.TableColumn{
		{Title: "帧", Width: 44, Align: s.End}, {Title: "[IMAGE] 图片", MinWidth: 150}, {Title: "序号", Width: 48, Align: s.End},
		{Title: "位置", Width: 92}, {Title: "延迟", Width: 64, Align: s.End}, {Title: "缩放", Width: 84},
		{Title: "图像效果", Width: 104}, {Title: "其他", MinWidth: 120},
	}, func(i, col int) {
		f, text := frames[i], ""
		switch col {
		case 0:
			text = strconv.Itoa(i + 1)
		case 1:
			if f.ImagePath == "" {
				ui.Text("（空帧）").Style(stOneLine, stMuted)
				return
			}
			ui.Text(path.Base(strings.ReplaceAll(f.ImagePath, `\`, "/"))).Style(stOneLine).Tooltip(f.ImagePath)
			return
		case 2:
			text = strconv.Itoa(f.ImageIndex)
		case 3:
			text = fmt.Sprintf("(%d, %d)", f.PosX, f.PosY)
		case 4:
			text = fmt.Sprintf("%dms", aniDelay(f).Milliseconds())
		case 5:
			text = fmt.Sprintf("%.4g × %.4g", f.ScaleX, f.ScaleY)
		case 6:
			if text = f.GraphicEffect; text == "" {
				text = "—"
			}
		case 7:
			text = aniFrameExtras(f)
		}
		ui.Text(text).Style(stOneLine, stSmall).Tooltip(text)
	}).Select(sel).RowHeight(26).RowLabel(func(i int) string { return fmt.Sprintf("第 %d 帧", i+1) }).Label("帧列表").
		Style(s.Width(s.Fill), s.Height(210), s.NoShrink(true))
	table.Rows.SelectionColor(colSelected).SelectionTextColor(s.Palette.Text)
	ui.Watch(pl.frame.Get, func(i, _ int) {
		sel.Set(i)
		if first, last := table.Rows.Visible(); last > first && (i < first || i >= last) {
			table.Rows.ScrollTo(i, s.Center)
		}
	})
}

func aniFrameExtras(f domain.ANIFrame) string {
	var out []string
	if f.RotateDeg != 0 {
		out = append(out, fmt.Sprintf("旋转 %.4g°", f.RotateDeg))
	}
	if f.FlipType != "" {
		out = append(out, "翻转 "+f.FlipType)
	}
	if f.RGBA != [4]uint8{255, 255, 255, 255} && f.RGBA != [4]uint8{} {
		out = append(out, fmt.Sprintf("RGBA %d,%d,%d,%d", f.RGBA[0], f.RGBA[1], f.RGBA[2], f.RGBA[3]))
	}
	if n := len(f.DamageBox); n > 0 {
		out = append(out, fmt.Sprintf("受击框 %d", n))
	}
	if n := len(f.AttackBox); n > 0 {
		out = append(out, fmt.Sprintf("攻击框 %d", n))
	}
	if f.PlaySound != "" {
		out = append(out, "音效 "+f.PlaySound)
	}
	if f.LoopStart {
		out = append(out, "循环段开始")
	}
	if f.LoopEnd > 0 {
		out = append(out, fmt.Sprintf("循环段结束 ×%d", f.LoopEnd))
	}
	return strings.Join(out, " · ")
}
