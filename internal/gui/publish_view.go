package gui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"pvfforge/internal/app"
	"pvfforge/internal/aradgate"
	"pvfforge/internal/workspace"
)

const (
	publishReady = iota
	publishPacking
	publishUploading
	publishDeploying
	publishRollingBack
	publishLogs
	publishDone
	publishFailed
)

const publishLogTail = 200

type publishRun struct {
	note    *ui.Signal[string]
	deploy  *ui.Signal[bool]
	phase   *ui.Signal[int]
	bytes   *ui.Signal[byteCount]
	err     *ui.Signal[string]
	invalid *ui.Signal[bool]
	version *ui.Signal[*aradgate.Version]
	result  *ui.Signal[*aradgate.DeployResult]
	logs    *ui.Signal[string]
	force   bool
	cancel  context.CancelFunc
}

func (r *publishRun) busy() bool { return publishBusy(r.phase.Peek()) }

func publishBusy(phase int) bool { return phase > publishReady && phase < publishDone }

func (a *App) publish() {
	if a.busy() {
		return
	}
	if !a.p.AradGate().Connected() {
		a.ask.Set(&question{
			title: "尚未连接 AradGate", detail: "请先在设置页填写网关地址并完成授权登录，然后再推送。",
			yes: "前往设置", no: "取消", do: func() { a.page.Set(pageSettings) },
		})
		return
	}
	a.confirmDrafts(a.publishCheck)
}

func (a *App) publishCheck() {
	if a.busy() {
		return
	}
	a.saving.Set(true)
	a.bg(func() func() {
		r, err := a.p.Validate()
		return func() {
			a.saving.Set(false)
			if err != nil {
				a.fail("校验失败", err)
				return
			}
			a.changes.report.Set(&r)
			if r.OK {
				a.publishOpen(false)
				return
			}
			a.ask.Set(&question{
				title:  "暂存内容没有通过校验",
				detail: "推送的 PVF 可能无法在游戏中正常使用。详细问题列在页面下方的校验报告中。",
				yes:    "仍然推送", no: "返回检查", danger: true,
				do: func() { a.publishOpen(true) },
			})
		}
	})
}

func (a *App) publishOpen(force bool) {
	a.arad.publish.Set(&publishRun{
		note: ui.NewSignal(app.PublishNote(len(a.changes.files.Peek()))), deploy: ui.NewSignal(true), phase: ui.NewSignal(publishReady),
		bytes: ui.NewSignal(byteCount{}), err: ui.NewSignal(""), invalid: ui.NewSignal(false), version: ui.NewSignal[*aradgate.Version](nil),
		result: ui.NewSignal[*aradgate.DeployResult](nil), logs: ui.NewSignal(""), force: force, cancel: func() {},
	})
}

func (a *App) publishFail(run *publishRun, title string, err error) {
	run.err.Set(title + "：" + aradError(err).Error())
	run.phase.Set(publishFailed)
}

func (a *App) publishStart(run *publishRun) {
	if run.busy() || a.busy() {
		return
	}
	g := &a.arad
	c, err := a.p.AradGate().Client()
	if err != nil {
		a.publishFail(run, "无法推送", err)
		return
	}
	ctx, cancel := context.WithCancel(g.ctx)
	run.cancel = cancel
	run.err.Set("")
	run.invalid.Set(false)
	run.bytes.Set(byteCount{})
	run.phase.Set(publishPacking)
	a.saving.Set(true)
	note, deploy, force := strings.TrimSpace(run.note.Peek()), run.deploy.Peek(), run.force
	g.work.Add(1)
	a.bg(func() func() {
		defer g.work.Done()
		defer cancel()
		v, res, err := a.repackAndUpload(ctx, c, run, note, force)
		return func() {
			a.saving.Set(false)
			if res != nil {
				a.changes.report.Set(&res.Validation)
			}
			switch {
			case errors.Is(err, workspace.ErrValidation):
				run.invalid.Set(true)
				a.publishFail(run, "暂存内容没有通过校验", err)
			case err != nil:
				a.publishFail(run, "推送未完成", err)
			default:
				run.version.Set(v)
				if deploy {
					a.publishDeploy(run)
				} else {
					run.phase.Set(publishDone)
				}
			}
		}
	})
}

func (a *App) repackAndUpload(ctx context.Context, c *aradgate.Client, run *publishRun, note string, force bool) (*aradgate.Version, *workspace.RepackResult, error) {
	dir, err := os.MkdirTemp("", "pvfforge-aradgate-*")
	if err != nil {
		return nil, nil, err
	}
	defer os.RemoveAll(dir)
	tmp := filepath.Join(dir, "Script.pvf")
	res, err := a.p.Repack(tmp, force)
	if err == nil {
		err = ctx.Err()
	}
	if err != nil {
		return nil, res, err
	}
	a.c.Post(func() {
		a.saving.Set(false)
		run.phase.Set(publishUploading)
	})
	v, err := c.Upload(ctx, tmp, filepath.Base(a.p.Config().PVFPath), note, a.aradProgress(run.bytes))
	return v, res, err
}

func (a *App) publishDeploy(run *publishRun) {
	id := run.version.Peek().ID
	a.publishSwitch(run, publishDeploying, "已上传，但部署失败", func(ctx context.Context, c *aradgate.Client) (*aradgate.DeployResult, error) {
		return c.Deploy(ctx, id, true)
	})
}

func (a *App) publishRollback(run *publishRun) {
	id := run.result.Peek().BackupVersionID
	a.publishSwitch(run, publishRollingBack, "回滚失败", func(ctx context.Context, c *aradgate.Client) (*aradgate.DeployResult, error) {
		return c.Rollback(ctx, id, true)
	})
}

func (a *App) publishSwitch(run *publishRun, phase int, failure string, act func(context.Context, *aradgate.Client) (*aradgate.DeployResult, error)) {
	if run.busy() && run.phase.Peek() != publishUploading {
		return
	}
	c, err := a.p.AradGate().Client()
	if err != nil {
		a.publishFail(run, failure, err)
		return
	}
	run.err.Set("")
	run.phase.Set(phase)
	a.bg(func() func() {
		res, err := act(a.arad.ctx, c)
		return func() {
			if err != nil {
				a.publishFail(run, failure, err)
				return
			}
			run.result.Set(res)
			if r := res.Restart; r != nil && !r.OK {
				run.err.Set("PVF 已生效，但频道重启失败：" + r.Error)
			}
			a.publishLoadLogs(run)
		}
	})
}

func (a *App) publishLoadLogs(run *publishRun) {
	c, err := a.p.AradGate().Client()
	if err != nil {
		run.phase.Set(publishDone)
		return
	}
	run.phase.Set(publishLogs)
	a.bg(func() func() {
		snap, err := c.Logs(a.arad.ctx, publishLogTail)
		return func() {
			run.phase.Set(publishDone)
			if err != nil {
				run.logs.Set("日志读取失败：" + aradError(err).Error())
				return
			}
			lines := make([]string, len(snap.Lines))
			for i, l := range snap.Lines {
				lines[i] = l.Line
			}
			run.logs.Set(strings.Join(lines, "\n"))
		}
	})
}

func (r *publishRun) statusText() string {
	switch r.phase.Get() {
	case publishPacking:
		return "重打包中…"
	case publishUploading:
		return "上传中 " + r.bytes.Get().String()
	case publishDeploying:
		return "部署并重启频道中…"
	case publishRollingBack:
		return "回滚并重启频道中…"
	case publishLogs:
		return "拉取启动日志…"
	case publishFailed:
		return "未完成"
	case publishDone:
		switch d := r.result.Get(); {
		case d == nil:
			return "上传完成，尚未部署"
		case d.Action == aradgate.ActionRollback:
			return "已回滚"
		}
		return "部署完成"
	}
	return ""
}

func (a *App) publishDialog(run *publishRun, panel ui.Element) {
	const title = "重打包并推送到 AradGate"
	panel.Style(s.Width(680), s.MaxWidth(680), s.Padding(20), s.Gap(12)).Label(title)
	busy := func() bool { return publishBusy(run.phase.Get()) }
	uploaded := func() bool { return run.version.Get() != nil }
	ui.Text(title).Style(s.FontSize(16), s.FontWeight(s.Semibold))
	ui.Text(func() string { return "目标：" + a.arad.conn.Get().URL }).Style(stSmall)
	ui.Show(func() bool { return !uploaded() }, func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Text("版本备注").Style(stMuted, s.NoShrink(true))
			ui.TextInput(run.note).Label("推送版本备注").Disabled(busy).Style(s.Grow(1), s.MinWidth(0))
		})
		ui.Checkbox(run.deploy, "上传后立即部署并重启频道").Disabled(busy)
		ui.Text("部署前服务器会自动备份线上 PVF，可随时回滚。重启频道会使在线玩家掉线。").Style(stSmall)
	})
	ui.Show(func() bool { return run.phase.Get() != publishReady }, func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Show(busy, func() { ui.Spinner().Style(s.Width(14), s.Height(14)) })
			ui.Text(run.statusText).Style(s.FontWeight(s.Semibold))
		})
	})
	ui.Show(func() bool { return run.phase.Get() == publishUploading }, func() {
		ui.ProgressBar(func() float64 { return run.bytes.Get().fraction() }).Style(s.Width(s.Fill)).Label("上传进度")
	})
	aradErrorText(run.err)
	ui.Show(uploaded, func() { a.publishResult(run) })

	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Justify(s.End), s.Padding(6, 0, 0, 0)).Children(func() {
		ui.Show(busy, func() {
			ui.Button("取消推送").OnClick(func() { run.cancel() }).
				Disabled(func() bool { return run.phase.Get() > publishUploading })
		}, func() {
			ui.Button("关闭").OnClick(func() { a.arad.publish.Set(nil) })
		})
		ui.Show(func() bool { return !uploaded() }, func() {
			ui.PrimaryButton(func() string {
				switch {
				case run.invalid.Get():
					return "忽略校验并推送"
				case run.phase.Get() == publishFailed:
					return "重试"
				}
				return "开始推送"
			}).Disabled(busy).OnClick(func() {
				run.force = run.force || run.invalid.Peek()
				a.publishStart(run)
			})
		})
		ui.Show(func() bool { return uploaded() && run.result.Get() == nil }, func() {
			ui.PrimaryButton("部署并重启频道").Disabled(busy).OnClick(func() { a.publishDeploy(run) })
		})
		ui.Show(func() bool { return run.result.Get() != nil }, func() {
			ui.Button("刷新日志").Disabled(busy).OnClick(func() { a.publishLoadLogs(run) })
		})
		ui.Show(func() bool {
			d := run.result.Get()
			return d != nil && d.Action != aradgate.ActionRollback && d.BackupVersionID != ""
		}, func() {
			ui.Button("一键回滚到上一版本").Disabled(busy).Style(s.TextColor(s.Palette.Danger)).OnClick(func() { a.publishRollback(run) })
		})
	})
}

func (a *App) publishResult(run *publishRun) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(6), s.Padding(12), s.Radius(6), s.Background(colCard)).Children(func() {
		ui.DynamicOn(run.version.Get, func(v *aradgate.Version) {
			if v != nil {
				aradFact("上传版本", fmt.Sprintf("%s · %s · %s", v.ID, mediaBytes(v.SizeBytes), v.Note), false)
			}
		})
		ui.DynamicOn(run.result.Get, func(d *aradgate.DeployResult) {
			if d == nil {
				return
			}
			aradFact("线上版本", d.Version.ID, false)
			if d.BackupVersionID != "" {
				aradFact("部署前版本", d.BackupVersionID, false)
			}
			index := "未触发"
			if d.IndexTriggered {
				index = "已触发重建"
			}
			aradFact("物品索引", index, false)
			if r := d.Restart; r != nil {
				switch {
				case !r.OK:
					aradFact("频道重启", "失败："+r.Error, true)
				case r.Completed:
					aradFact("频道重启", "已完成（"+r.Mode+"）", false)
				default:
					aradFact("频道重启", "已发出，仍在进行（"+r.Mode+"）", false)
				}
			}
		})
	})
	ui.Show(func() bool { return run.logs.Get() != "" }, func() {
		ui.Text("频道启动日志").Style(stSmall)
		ui.ScrollView().Label("频道启动日志").Style(s.Width(s.Fill), s.Height(200), s.Padding(10), s.Radius(6), s.Background(colCard)).Children(func() {
			ui.Text(run.logs).Style(stMono, s.LineHeight(1.5), s.Width(s.Fill)).Selectable()
		})
	})
}
