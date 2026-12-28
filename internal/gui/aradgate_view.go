package gui

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"pvfforge/internal/app"
	"pvfforge/internal/aradgate"
)

type aradState struct {
	conn     *ui.Signal[app.AradGateConn]
	url      *ui.Signal[string]
	token    *ui.Signal[string]
	login    *ui.Signal[*aradLogin]
	checking *ui.Signal[bool]
	status   *ui.Signal[*aradStatus]
	pull     *ui.Signal[*aradPull]
	publish  *ui.Signal[*publishRun]
	seq      int

	ctx    context.Context
	cancel context.CancelFunc
	// work counts the jobs that remove a temporary file as they end.
	work sync.WaitGroup
}

type aradLogin struct {
	auth   *ui.Signal[*aradgate.DeviceAuth]
	cancel context.CancelFunc
}

type aradStatus struct {
	actor                        *aradgate.Actor
	versions                     *aradgate.VersionList
	channel                      *aradgate.ChannelStatus
	err, versionsErr, channelErr error
}

const (
	pullChoosing = iota
	pullRunning
	pullDone
)

type aradPull struct {
	rows   *ui.Signal[[]aradRow]
	sel    *ui.Signal[string]
	err    *ui.Signal[string]
	phase  *ui.Signal[int]
	bytes  *ui.Signal[byteCount]
	result *ui.Signal[*aradgate.Download]
	cancel context.CancelFunc
}

type aradRow struct{ id, title, detail string }

type byteCount struct{ done, total int64 }

func (t byteCount) fraction() float64 {
	if t.total <= 0 {
		return -1
	}
	return float64(t.done) / float64(t.total)
}

func (t byteCount) String() string {
	if t.total <= 0 {
		return mediaBytes(t.done)
	}
	return fmt.Sprintf("%d%%（%s / %s）", t.done*100/t.total, mediaBytes(t.done), mediaBytes(t.total))
}

func (g *aradState) init(conn app.AradGateConn) {
	g.conn = ui.NewSignal(conn)
	g.url, g.token = ui.NewSignal(conn.URL), ui.NewSignal("")
	g.login = ui.NewSignal[*aradLogin](nil)
	g.checking = ui.NewSignal(false)
	g.status = ui.NewSignal[*aradStatus](nil)
	g.pull = ui.NewSignal[*aradPull](nil)
	g.publish = ui.NewSignal[*publishRun](nil)
	g.ctx, g.cancel = context.WithCancel(context.Background())
}

// abort frees the dialogs after a panic of their background work.
func (g *aradState) abort() {
	g.checking.Set(false)
	if pl := g.pull.Peek(); pl != nil && pl.phase.Peek() == pullRunning {
		pl.phase.Set(pullChoosing)
	}
	if run := g.publish.Peek(); run != nil && run.busy() {
		run.phase.Set(publishFailed)
	}
}

func aradError(err error) error {
	var e *aradgate.APIError
	switch {
	case errors.Is(err, aradgate.ErrLoginDenied):
		return errors.New("该登录请求已在 AradGate 中被拒绝")
	case errors.Is(err, aradgate.ErrLoginExpired):
		return errors.New("确认码已过期，请重新发起授权")
	case errors.Is(err, context.Canceled):
		return errors.New("已取消")
	case errors.As(err, &e) && e.Status == http.StatusUnauthorized:
		return errors.New("Token 无效、已过期或已被撤销，请重新授权登录")
	case errors.As(err, &e) && e.Code == "INSUFFICIENT_SCOPE":
		return errors.New("Token 缺少所需权限（需要 ops:pvf 与 ops:channel），请重新授权登录")
	}
	return err
}

func (a *App) aradProgress(to *ui.Signal[byteCount]) aradgate.ProgressFunc {
	last := int64(-1)
	return func(done, total int64) {
		step := done >> 20
		if total > 0 {
			step = done * 200 / total
		}
		if step != last {
			last = step
			a.c.Post(func() { to.Set(byteCount{done, total}) })
		}
	}
}

func (a *App) aradLoginStart() {
	g := &a.arad
	if g.login.Peek() != nil {
		return
	}
	c, err := aradgate.New(g.url.Peek(), "")
	if err != nil {
		a.fail("网关地址无效", errors.New("请填写完整地址，例如 https://gate.example.com"))
		return
	}
	ctx, cancel := context.WithCancel(g.ctx)
	l := &aradLogin{auth: ui.NewSignal[*aradgate.DeviceAuth](nil), cancel: cancel}
	g.login.Set(l)
	a.bg(func() func() {
		d, err := c.StartDeviceAuth(ctx, "PvfForge", aradgate.Scopes)
		return func() {
			if g.login.Peek() != l {
				return
			}
			if err != nil {
				a.aradLoginStop()
				a.fail("无法发起授权", aradError(err))
				return
			}
			l.auth.Set(d)
			a.aradOpenBrowser(d.VerificationURL)
			go a.aradLoginWait(ctx, c, l, d)
		}
	})
}

func (a *App) aradOpenBrowser(url string) {
	a.c.OpenURLThen(url, func(err error) {
		if err != nil {
			a.fail("无法打开浏览器", errors.New("请手动复制授权链接到浏览器中打开"))
		}
	})
}

func (a *App) aradLoginWait(ctx context.Context, c *aradgate.Client, l *aradLogin, d *aradgate.DeviceAuth) {
	grant, err := c.WaitDeviceAuth(ctx, d)
	a.c.Post(func() {
		if a.arad.login.Peek() != l {
			return
		}
		a.aradLoginStop()
		if err == nil {
			if serr := a.p.SetAradGate(c.BaseURL(), grant.Token); serr != nil {
				err = fmt.Errorf("已授权，但登录信息未能保存：%w", serr)
			}
		}
		if err != nil {
			a.fail("AradGate 授权未完成", aradError(err))
			return
		}
		a.aradConnected()
		a.c.Toast("已连接 AradGate：" + grant.Name)
	})
}

func (a *App) aradLoginStop() {
	if l := a.arad.login.Peek(); l != nil {
		l.cancel()
		a.arad.login.Set(nil)
	}
}

func (a *App) aradConnected() {
	g := &a.arad
	conn := a.p.AradGate()
	g.conn.Set(conn)
	g.url.Set(conn.URL)
	g.token.Set("")
	a.aradRefresh(nil)
}

func (a *App) aradTest() {
	g := &a.arad
	base, err := aradgate.ParseURL(g.url.Peek())
	if err != nil {
		a.fail("网关地址无效", errors.New("请填写完整地址，例如 https://gate.example.com"))
		return
	}
	token := strings.TrimSpace(g.token.Peek())
	conn := a.p.AradGate()
	switch {
	case token == "" && !conn.Connected():
		a.fail("尚未配置 Token", errors.New("请使用浏览器授权登录，或手动填写 API Token"))
		return
	case token == "" && conn.URL != base:
		a.fail("需要重新授权", fmt.Errorf("已保存的 Token 属于 %s，不会发送给新地址", conn.URL))
		return
	case token == "":
		a.aradRefresh(func(st *aradStatus) {
			if st.err != nil {
				a.fail("连接失败", aradError(st.err))
			} else {
				a.c.Toast("连接正常：" + st.actor.Name)
			}
		})
		return
	}
	c, err := aradgate.New(base, token)
	if err != nil {
		a.fail("Token 无效", errors.New("Token 中含有空格或其他无效字符"))
		return
	}
	g.checking.Set(true)
	a.bg(func() func() {
		me, err := c.Me(g.ctx)
		if err == nil {
			err = a.p.SetAradGate(base, token)
		}
		return func() {
			g.checking.Set(false)
			if err != nil {
				a.fail("连接失败，Token 未保存", aradError(err))
				return
			}
			a.aradConnected()
			a.c.Toast("连接正常，Token 已保存：" + me.Name)
		}
	})
}

func (a *App) aradDisconnect() {
	g := &a.arad
	if err := a.p.ClearAradGate(); err != nil {
		a.fail("断开失败", err)
		return
	}
	g.seq++
	g.checking.Set(false)
	g.status.Set(nil)
	g.conn.Set(a.p.AradGate())
	a.c.Toast("已断开并删除本机 Token；如需作废请在 AradGate 控制台撤销")
}

func (a *App) aradRefresh(then func(*aradStatus)) {
	g := &a.arad
	c, err := a.p.AradGate().Client()
	if err != nil {
		return
	}
	g.seq++
	seq := g.seq
	g.checking.Set(true)
	a.bg(func() func() {
		st := &aradStatus{}
		if st.actor, st.err = c.Me(g.ctx); st.err == nil {
			var both sync.WaitGroup
			both.Go(func() { st.versions, st.versionsErr = c.Versions(g.ctx) })
			both.Go(func() { st.channel, st.channelErr = c.ChannelStatus(g.ctx) })
			both.Wait()
		}
		return func() {
			if seq != g.seq {
				return
			}
			g.checking.Set(false)
			g.status.Set(st)
			if then != nil {
				then(st)
			}
		}
	})
}

func (a *App) aradPullOpen() {
	g := &a.arad
	c, err := a.p.AradGate().Client()
	if err != nil {
		a.fail("尚未连接 AradGate", errors.New("请先完成授权登录"))
		return
	}
	pl := &aradPull{
		rows: ui.NewSignalFunc[[]aradRow](nil, nil), sel: ui.NewSignal(aradgate.Live), err: ui.NewSignal(""), phase: ui.NewSignal(pullChoosing),
		bytes: ui.NewSignal(byteCount{}), result: ui.NewSignal[*aradgate.Download](nil), cancel: func() {},
	}
	g.pull.Set(pl)
	a.bg(func() func() {
		l, err := c.Versions(g.ctx)
		return func() {
			if err != nil {
				pl.err.Set(aradError(err).Error())
				return
			}
			rows := aradRows(l)
			if len(rows) == 0 {
				pl.err.Set("服务器上还没有可下载的 PVF")
			} else if !l.Live.Exists {
				pl.sel.Set(rows[0].id)
			}
			pl.rows.Set(rows)
		}
	})
}

func aradRows(l *aradgate.VersionList) []aradRow {
	var rows []aradRow
	if l.Live.Exists {
		rows = append(rows, aradRow{aradgate.Live, "当前线上 PVF（live）", fmt.Sprintf("%s · %.12s", mediaBytes(l.Live.SizeBytes), l.Live.SHA256)})
	}
	for _, v := range l.Versions {
		title := v.Note
		if title == "" {
			title = v.Filename
		}
		rows = append(rows, aradRow{v.ID, title, fmt.Sprintf("%s · %s · %s · %.12s", v.ID, v.CreatedAt.Local().Format("2006-01-02 15:04"), mediaBytes(v.SizeBytes), v.SHA256)})
	}
	return rows
}

func (a *App) aradPullSave(pl *aradPull) {
	id := pl.sel.Peek()
	suggested := filepath.Join(filepath.Dir(a.p.Config().PVFPath), "Script_"+id+".pvf")
	a.pick(func() (string, error) {
		return a.dialogs.SaveFile("保存拉取的 PVF", suggested, "PVF 文件", "pvf")
	}, func(dest string) {
		if filepath.Ext(dest) == "" {
			if dest += ".pvf"; fileExists(dest) {
				pl.err.Set(dest + " 已存在，请选择其他文件名")
				return
			}
		}
		if a.p.Config().CheckDownloadDest(dest) != nil {
			pl.err.Set("不能覆盖正在使用的 PVF 或参考 PVF，请选择新的文件名")
			return
		}
		a.aradPullStart(pl, id, dest)
	})
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func (a *App) aradPullStart(pl *aradPull, id, dest string) {
	g := &a.arad
	c, err := a.p.AradGate().Client()
	if err != nil || pl.phase.Peek() != pullChoosing || g.pull.Peek() != pl {
		return
	}
	ctx, cancel := context.WithCancel(g.ctx)
	pl.cancel = cancel
	pl.err.Set("")
	pl.bytes.Set(byteCount{})
	pl.phase.Set(pullRunning)
	g.work.Add(1)
	a.bg(func() func() {
		defer g.work.Done()
		defer cancel()
		d, err := c.Download(ctx, id, dest, a.aradProgress(pl.bytes))
		return func() {
			if err != nil {
				pl.phase.Set(pullChoosing)
				pl.err.Set("下载未完成：" + aradError(err).Error())
				return
			}
			pl.result.Set(d)
			pl.phase.Set(pullDone)
		}
	})
}

func (a *App) aradPullUse(path string) {
	a.arad.pull.Set(nil)
	a.guardDrafts("打开拉取的 PVF", func() {
		if !a.busy() && !a.busyScanning() {
			a.openPVF(path, func() error { return a.p.OpenPVF(path) }, true)
		}
	})
}

func (a *App) aradDialogs() {
	g := &a.arad
	// A running transfer keeps its dialog open.
	ui.Watch(g.pull.Get, func(pl, was *aradPull) {
		if pl == nil && was != nil && was.phase.Peek() == pullRunning {
			g.pull.Set(was)
		}
	})
	ui.DialogFor(g.pull, a.aradPullDialog)
	ui.Watch(g.publish.Get, func(run, was *publishRun) {
		if run == nil && was != nil && was.busy() {
			g.publish.Set(was)
		}
	})
	ui.DialogFor(g.publish, a.publishDialog)
}

func aradErrorText(sig *ui.Signal[string]) {
	ui.Show(func() bool { return sig.Get() != "" }, func() {
		ui.Text(sig).Style(s.TextColor(s.Palette.Danger), s.LineHeight(1.5), s.Width(s.Fill)).Selectable()
	})
}

func (a *App) aradPullDialog(pl *aradPull, panel ui.Element) {
	panel.Style(s.Width(620), s.MaxWidth(620), s.Padding(20), s.Gap(12)).Label("从 AradGate 拉取 PVF")
	ui.Text("从 AradGate 拉取 PVF").Style(s.FontSize(16), s.FontWeight(s.Semibold))
	is := func(phase int) func() bool { return func() bool { return pl.phase.Get() == phase } }
	ui.Show(is(pullChoosing), func() {
		ui.Show(func() bool { return len(pl.rows.Get()) == 0 && pl.err.Get() == "" }, func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Spinner().Style(s.Width(14), s.Height(14))
				ui.Text("正在读取版本列表…").Style(stMuted)
			})
		})
		ui.Show(func() bool { return len(pl.rows.Get()) > 0 }, func() {
			ui.List(pl.rows, func(r aradRow) string { return r.id }, func(r aradRow, _ ui.ListRow) {
				ui.Column().Style(stFill, s.Padding(0, 12), s.Gap(1), s.Justify(s.Center)).Children(func() {
					ui.Text(r.title).Style(stOneLine, s.FontWeight(s.Medium))
					ui.Text(r.detail).Style(stOneLine, stSmall)
				})
			}).Select(pl.sel).RowHeight(48).RowLabel(func(r aradRow) string { return r.id }).
				SelectionColor(colSelected).SelectionTextColor(s.Palette.Text).
				Label("AradGate 版本").Style(s.Width(s.Fill), s.Height(260), s.Background(colCard), s.Radius(6))
		})
	})
	ui.Show(is(pullRunning), func() {
		ui.Text(func() string { return "正在下载 " + pl.bytes.Get().String() })
		ui.ProgressBar(func() float64 { return pl.bytes.Get().fraction() }).Style(s.Width(s.Fill)).Label("下载进度")
	})
	ui.Show(is(pullDone), func() {
		ui.DynamicOn(pl.result.Get, func(d *aradgate.Download) {
			if d == nil {
				return
			}
			verified := "下载完成，SHA-256 校验一致"
			if !d.Verified {
				verified = "下载完成，但服务器没有提供校验值，无法核对完整性"
			}
			ui.Text(verified).Style(s.FontWeight(s.Semibold))
			ui.Text(fmt.Sprintf("%s\n%s · %s", d.Path, mediaBytes(d.SizeBytes), d.SHA256)).Style(stSmall, stMono, s.Width(s.Fill)).Selectable()
		})
	})
	aradErrorText(pl.err)
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Justify(s.End), s.Padding(6, 0, 0, 0)).Children(func() {
		ui.Show(is(pullRunning), func() {
			ui.Button("取消下载").OnClick(func() { pl.cancel() })
		}, func() {
			ui.Button("关闭").OnClick(func() { a.arad.pull.Set(nil) })
		})
		ui.Show(is(pullChoosing), func() {
			ui.PrimaryButton("选择保存位置并下载").Disabled(func() bool { return len(pl.rows.Get()) == 0 || pl.sel.Get() == "" }).
				OnClick(func() { a.aradPullSave(pl) })
		})
		ui.Show(is(pullDone), func() {
			ui.Button("在文件夹中显示").OnClick(func() { a.reveal(pl.result.Peek().Path) })
			ui.PrimaryButton("在 PvfForge 中打开").OnClick(func() { a.aradPullUse(pl.result.Peek().Path) })
		})
	})
}

func (a *App) aradSettings(card s.Attr) {
	g := &a.arad
	connected := func() bool { return g.conn.Get().Connected() }
	fromEnv := func() bool { return g.conn.Get().TokenFromEnv }
	loggingIn := func() bool { return g.login.Get() != nil }
	locked := func() bool { return loggingIn() || g.checking.Get() || fromEnv() }
	ui.Column().Style(card).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12), s.Wrap(true)).Children(func() {
			ui.Column().Style(s.Gap(2)).Children(func() {
				ui.Text("AradGate 网关").Style(s.FontSize(16), s.FontWeight(s.Semibold))
				ui.Text("连接 AradGate 服务端：拉取线上 PVF，或把修改重打包后直接推送、部署并重启频道。").Style(stSmall)
			})
			ui.PrimaryButton("浏览器授权登录").OnClick(a.aradLoginStart).Disabled(locked)
		})

		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Text("网关地址").Style(stMuted, s.Width(176), s.NoShrink(true))
			ui.TextInput(g.url).Placeholder("https://gate.example.com").Label("AradGate 网关地址").Disabled(locked).Style(s.Grow(1), s.MinWidth(0))
		})
		ui.Show(func() bool { return aradgate.Unencrypted(g.url.Get()) }, func() {
			ui.Text("此地址未加密，Token 会以明文传输；公网环境请使用 https://。").Style(stSmall, s.TextColor(s.Palette.Warning))
		})

		ui.DynamicOn(g.login.Get, func(l *aradLogin) {
			if l != nil {
				a.aradLoginCard(l)
			}
		})

		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Text(func() string {
				if connected() {
					return "API Token（已配置）"
				}
				return "API Token（备选）"
			}).Style(stMuted, s.Width(176), s.NoShrink(true))
			ui.TextInput(g.token).Password(true).OnSubmit(a.aradTest).Placeholder(func() string {
				if connected() {
					return "填写新 Token 可替换"
				}
				return "无法使用浏览器授权时，粘贴控制台生成的 Token"
			}).Label("AradGate API Token").Disabled(locked).Style(s.Grow(1), s.MinWidth(0))
			ui.Button("测试连接").OnClick(a.aradTest).Disabled(func() bool { return loggingIn() || g.checking.Get() }).
				Tooltip("新填写的 Token 验证通过后才会保存").Style(s.NoShrink(true))
			ui.Button("断开连接").OnClick(a.aradDisconnect).Disabled(func() bool { return !connected() || locked() }).Style(s.NoShrink(true))
		})
		ui.Show(fromEnv, func() {
			ui.Text("Token 来自环境变量 " + app.EnvAradGateToken + "，优先于此处的设置。").Style(stSmall)
		})

		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Text("状态").Style(stMuted)
			ui.Text(func() string {
				st := g.status.Get()
				switch {
				case !connected():
					return "○ 未连接"
				case g.checking.Get():
					return "正在检查…"
				case st != nil && st.err != nil:
					return "● 已配置，但连接异常"
				case st != nil:
					return "● 已连接"
				}
				return "● 已配置"
			}).Style(s.FontWeight(s.Semibold), s.TextColor(func() s.Color {
				switch st := g.status.Get(); {
				case !connected():
					return s.Palette.TextMuted
				case st != nil && st.err != nil:
					return colMCPErr
				}
				return colMCPOn
			}))
			ui.Spacer()
			ui.Button("从 AradGate 拉取 PVF").OnClick(a.aradPullOpen).Disabled(func() bool { return !connected() })
		})
		ui.DynamicOn(g.status.Get, func(st *aradStatus) {
			if st != nil {
				aradStatusRows(st)
			}
		})
	})
}

func (a *App) aradLoginCard(l *aradLogin) {
	ui.Column().Style(s.Width(s.Fill), s.Padding(14), s.Gap(10), s.Radius(6), s.Background(colCard), s.BorderWidth(1), s.BorderColor(s.Palette.Accent)).Children(func() {
		ui.DynamicOn(l.auth.Get, func(d *aradgate.DeviceAuth) {
			ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center), s.Wrap(true)).Children(func() {
				if d == nil {
					ui.Text("正在连接网关…").Style(stMuted, s.Grow(1))
				} else {
					ui.Text(d.UserCode).Label("确认码").Style(stMono, s.FontSize(28), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.LetterSpacing(2), s.NoWrap(true)).Selectable()
					ui.Button("复制确认码").OnClick(func() { a.copySnippet("确认码", d.UserCode) })
					ui.Button("重新打开浏览器").OnClick(func() { a.aradOpenBrowser(d.VerificationURL) })
					ui.Spacer()
				}
				ui.Button("取消授权").OnClick(a.aradLoginStop)
			})
			if d != nil {
				ui.Text("请在浏览器中登录 AradGate，核对确认码一致后批准。批准后这里会自动完成连接。").Style(stSmall)
				ui.Text(d.VerificationURL).Style(stSmall, stMono).Selectable()
			}
		})
	})
}

func aradFact(label, value string, bad bool) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Start)).Children(func() {
		ui.Text(label).Style(stSmall, s.Width(110), s.NoShrink(true))
		el := ui.Text(value).Style(s.FontSize(12), s.Grow(1), s.MinWidth(0)).Selectable()
		if bad {
			el.Style(s.TextColor(colMCPErr))
		}
	})
}

func aradStatusRows(st *aradStatus) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(6), s.Padding(12), s.Radius(6), s.Background(colCard)).Children(func() {
		if st.err != nil {
			aradFact("连接", aradError(st.err).Error(), true)
			return
		}
		aradFact("身份", st.actor.Name+"（"+strings.Join(st.actor.Scopes, "、")+"）", false)
		if st.versionsErr != nil {
			aradFact("线上 PVF", aradError(st.versionsErr).Error(), true)
		} else {
			live := st.versions.Live
			switch {
			case live.Error != "":
				aradFact("线上 PVF", live.Error, true)
			case !live.Exists:
				aradFact("线上 PVF", "尚未部署", false)
			default:
				id := live.VersionID
				if id == "" {
					id = "尚未归档"
				}
				aradFact("线上 PVF", fmt.Sprintf("%s · %s · SHA-256 %s", id, mediaBytes(live.SizeBytes), live.SHA256), false)
			}
			aradFact("归档版本", fmt.Sprintf("%d 个", len(st.versions.Versions)), false)
		}
		if st.channelErr != nil {
			aradFact("频道", aradError(st.channelErr).Error(), true)
			return
		}
		box, db := st.channel.Container, st.channel.Database
		aradFact("频道容器", strings.TrimSpace(box.Name+" "+box.Status+" "+box.Health+" "+box.Error), !box.Running)
		if db.Connected {
			aradFact("MySQL", fmt.Sprintf("已连接（%.1f ms）", db.LatencyMS), false)
		} else {
			aradFact("MySQL", "未连接 "+db.Error, true)
		}
	})
}
