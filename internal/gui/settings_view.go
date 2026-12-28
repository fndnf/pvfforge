package gui

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"pvfforge/internal/api"
	"pvfforge/internal/app"
	"pvfforge/internal/mcp"
	"pvfforge/internal/mcp/ops"
	"pvfforge/internal/pvf"
)

var (
	colMCPOn  = s.Hex("#6DD58C")
	colMCPErr = s.Hex("#F27474")
)

type mcpState struct {
	server      *mcp.HTTPServer
	running     *ui.Signal[bool]
	endpoint    *ui.Signal[string]
	host        *ui.Signal[string]
	portText    *ui.Signal[string]
	token       *ui.Signal[string]
	readOnly    *ui.Signal[bool]
	originsText *ui.Signal[string]
	auto        *ui.Signal[bool]
	snippet     *ui.Signal[int]
	logs        *ui.Signal[[]mcp.CallLog]
}

func (m *mcpState) init(cfg app.Config) {
	port := cfg.MCPPort
	if port <= 0 || port > 65535 {
		port = app.DefaultMCPPort
	}
	host := strings.TrimSpace(cfg.MCPHost)
	if host != "0.0.0.0" {
		host = "127.0.0.1"
	}
	m.running = ui.NewSignal(false)
	m.endpoint = ui.NewSignal("")
	m.host = ui.NewSignal(host)
	m.portText = ui.NewSignal(strconv.Itoa(port))
	m.token = ui.NewSignal(strings.TrimSpace(cfg.MCPToken))
	m.readOnly = ui.NewSignal(cfg.MCPReadOnly)
	m.originsText = ui.NewSignal(strings.Join(cfg.MCPAllowedOrigins, ", "))
	m.auto = ui.NewSignal(cfg.MCPAutoStart)
	m.snippet = ui.NewSignal(0)
	m.logs = ui.NewSignalFunc[[]mcp.CallLog](nil, nil)
}

func (a *App) currentMCPSettings() app.MCPSettings {
	m := &a.mcp
	port, _ := strconv.Atoi(strings.TrimSpace(m.portText.Peek()))
	return app.MCPSettings{
		AutoStart:      m.auto.Peek(),
		Host:           strings.TrimSpace(m.host.Peek()),
		Port:           port,
		Token:          strings.TrimSpace(m.token.Peek()),
		ReadOnly:       m.readOnly.Peek(),
		AllowedOrigins: app.ParseAllowedOrigins(m.originsText.Peek()),
	}
}

func generateAPIToken() string {
	var b [24]byte
	if _, err := rand.Read(b[:]); err != nil {
		return ""
	}
	return "pvf_" + hex.EncodeToString(b[:])
}

func preferredLANIP() string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok || ipNet.IP == nil || ipNet.IP.IsLoopback() {
				continue
			}
			if ip4 := ipNet.IP.To4(); ip4 != nil && !ip4.IsLinkLocalUnicast() {
				return ip4.String()
			}
		}
	}
	return ""
}

func (m *mcpState) log(entry mcp.CallLog) {
	m.logs.Update(func(cur []mcp.CallLog) []mcp.CallLog {
		out := append([]mcp.CallLog{entry}, cur...)
		if len(out) > 100 {
			out = out[:100]
		}
		return out
	})
}

func (a *App) startMCP() {
	m := &a.mcp
	if m.server != nil && m.server.Running() {
		return
	}
	port, err := strconv.Atoi(strings.TrimSpace(m.portText.Peek()))
	if err != nil || port < 1 || port > 65535 {
		a.fail("端口无效", fmt.Errorf("请输入 1 ~ 65535 之间的端口号"))
		return
	}
	host := strings.TrimSpace(m.host.Peek())
	if host == "" {
		host = "127.0.0.1"
	}
	token := strings.TrimSpace(m.token.Peek())
	if !mcp.IsLoopbackHost(host) && token == "" {
		a.fail("需要 API Token", fmt.Errorf("监听 %s（局域网访问）必须先设置 API Token，请点击「生成随机 Token」或手动填写后再启动", host))
		return
	}
	readOnly := m.readOnly.Peek()
	ses := ops.NewSessionFromService(a.p.Service())
	srv := mcp.NewServer(ses, mcp.Options{
		Version:     app.Version,
		AllowRepack: false,
		ReadOnly:    readOnly,
		OnToolCall: func(entry mcp.CallLog) {
			if a.c == nil {
				return
			}
			a.c.Post(func() {
				m.log(entry)
				if entry.OK && mcp.IsMutatingTool(entry.Tool) {
					a.onExternalMCPMutation(entry.Tool)
				}
			})
		},
	})
	origins := app.ParseAllowedOrigins(m.originsText.Peek())
	hs := mcp.NewHTTPServerWithOptions(srv, mcp.HTTPOptions{
		Host:           host,
		Token:          token,
		AllowedOrigins: origins,
	})
	hs.SetExtraHandler(api.Handler(api.Options{
		Session:  ses,
		Version:  app.Version,
		Token:    token,
		ReadOnly: readOnly,
		CallMu:   hs.CallMutex(),
		OnCall:   a.logAPICall,
		UIBridge: apiBridge{a},
	}))
	if err := hs.Start(port); err != nil {
		a.fail("启动内置 MCP 服务失败", err)
		return
	}
	m.server = hs
	m.running.Set(true)
	m.endpoint.Set(hs.Endpoint())
	_ = a.p.SetMCPServerConfig(a.currentMCPSettings())
	if a.c != nil {
		a.c.Toast("内置服务已启动：" + hs.Endpoint())
	}
}

func (a *App) applyMCPOrigins() {
	m := &a.mcp
	origins := app.ParseAllowedOrigins(m.originsText.Peek())
	m.originsText.Set(strings.Join(origins, ", "))
	if err := a.p.SetMCPServerConfig(a.currentMCPSettings()); err != nil {
		a.fail("保存 CORS 设置失败", err)
		return
	}
	if m.server != nil && m.server.Running() {
		m.server.SetAllowedOrigins(origins)
	}
	if a.c != nil {
		if len(origins) == 0 {
			a.c.Toast("已保存 CORS：仅允许本机来源")
		} else {
			a.c.Toast("已保存 CORS 允许来源：" + strings.Join(origins, ", "))
		}
	}
}

func (a *App) stopMCP() {
	m := &a.mcp
	if m.server == nil {
		return
	}
	_ = m.server.Stop()
	m.server = nil
	m.running.Set(false)
	m.endpoint.Set("")
	if a.c != nil {
		a.c.Toast("内置 MCP 服务已停止")
	}
}

func (a *App) onExternalMCPMutation(tool string) {
	if tool == "pvf_open" {
		a.refreshInfo()
		a.reindex(func() {
			a.search()
			if a.browse.mode.Peek() == modeTree {
				a.loadTree()
			}
		})
		return
	}
	a.reloadDocs()
	a.stagingChanged()
	if a.page.Peek() == pageChanges {
		a.loadChanges()
	}
}

func (a *App) copySnippet(label, text string) {
	if a.copyText == nil {
		a.fail("无法复制", fmt.Errorf("当前环境未接通剪贴板"))
		return
	}
	if err := a.copyText(text); err != nil {
		a.fail("复制失败", err)
		return
	}
	a.c.Toast("已复制" + label)
}

func currentExePath() string {
	exe, err := os.Executable()
	if err != nil || exe == "" {
		return "pvfforge"
	}
	return exe
}

func (a *App) mcpHTTPURL() string {
	host := strings.TrimSpace(a.mcp.host.Get())
	displayHost := "127.0.0.1"
	if host == "0.0.0.0" {
		if lan := preferredLANIP(); lan != "" {
			displayHost = lan
		}
	}
	if ep := a.mcp.endpoint.Get(); ep != "" {
		if strings.Contains(ep, "://0.0.0.0:") || strings.Contains(ep, "://[::]:") {
			if i := strings.LastIndex(ep, ":"); i >= 0 {
				return fmt.Sprintf("http://%s%s", displayHost, ep[i:])
			}
		}
		return ep
	}
	port := strings.TrimSpace(a.mcp.portText.Get())
	if port == "" {
		port = strconv.Itoa(app.DefaultMCPPort)
	}
	return fmt.Sprintf("http://%s:%s/mcp", displayHost, port)
}

func (a *App) mcpHTTPJSON() string {
	entry := map[string]any{
		"type": "http",
		"url":  a.mcpHTTPURL(),
	}
	if tok := strings.TrimSpace(a.mcp.token.Get()); tok != "" {
		entry["headers"] = map[string]string{
			"Authorization": "Bearer " + tok,
		}
	}
	payload := map[string]any{
		"mcpServers": map[string]any{
			"pvfforge": entry,
		},
	}
	b, _ := json.MarshalIndent(payload, "", "  ")
	return string(b)
}

func (a *App) mcpHTTPClaudeCmd() string {
	if tok := strings.TrimSpace(a.mcp.token.Get()); tok != "" {
		return fmt.Sprintf(`claude mcp add --transport http pvfforge %s --header "Authorization: Bearer %s"`, a.mcpHTTPURL(), tok)
	}
	return fmt.Sprintf("claude mcp add --transport http pvfforge %s", a.mcpHTTPURL())
}

func (a *App) mcpStdioJSON() string {
	in := a.info.Get()
	args := []string{"mcp"}
	if in.PVFPath != "" {
		args = append(args, "--pvf", in.PVFPath)
	}
	if in.ClientDir != "" {
		args = append(args, "--client", in.ClientDir)
	}
	if in.KBDir != "" {
		args = append(args, "--kb", in.KBDir)
	}
	payload := map[string]any{
		"mcpServers": map[string]any{
			"pvfforge": map[string]any{
				"command": currentExePath(),
				"args":    args,
			},
		},
	}
	b, _ := json.MarshalIndent(payload, "", "  ")
	return string(b)
}

func (a *App) mcpStdioClaudeCmd() string {
	in := a.info.Get()
	parts := []string{fmt.Sprintf("claude mcp add pvfforge -- %q mcp", currentExePath())}
	if in.PVFPath != "" {
		parts = append(parts, fmt.Sprintf("--pvf %q", in.PVFPath))
	}
	if in.ClientDir != "" {
		parts = append(parts, fmt.Sprintf("--client %q", in.ClientDir))
	}
	if in.KBDir != "" {
		parts = append(parts, fmt.Sprintf("--kb %q", in.KBDir))
	}
	return strings.Join(parts, " ")
}

// snippet is a tab with two ready-to-copy texts.
type snippet struct{ button, name, title, text string }

func (a *App) snippets(tab int) [2]snippet {
	switch tab {
	case 0:
		return [2]snippet{
			{"一键复制 JSON 配置", " HTTP MCP JSON 配置", "", a.mcpHTTPJSON()},
			{"复制 Claude Code 命令", " Claude Code HTTP 接入命令", "Claude Code： ", a.mcpHTTPClaudeCmd()},
		}
	case 1:
		return [2]snippet{
			{"一键复制 JSON 配置", " Stdio MCP JSON 配置", "", a.mcpStdioJSON()},
			{"复制 Claude Code 命令", " Claude Code Stdio 接入命令", "Claude Code： ", a.mcpStdioClaudeCmd()},
		}
	}
	return [2]snippet{
		{"复制 curl 示例", " curl 示例", "", a.apiCurlExample()},
		{"复制 Python 示例", " Python 示例", "Python：\n", a.apiPythonExample()},
	}
}

func (a *App) settingsView() {
	m := &a.mcp
	card := s.Of(
		s.Width(s.Fill),
		s.Padding(18),
		s.Gap(14),
		s.Radius(8),
		s.Background(colBar),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	)

	ui.ScrollView().Style(stGrow).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(980), s.Padding(24), s.Gap(20)).Children(func() {

			ui.Column().Style(card).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
					ui.Column().Style(s.Gap(2)).Children(func() {
						ui.Text("工作区与资源路径").Style(s.FontSize(16), s.FontWeight(s.Semibold))
						ui.Text("所有路径在此统一配置并自动保存，桌面端与内置/Stdio MCP 共享同一份配置。").Style(stSmall)
					})
				})

				a.pathRow("主 PVF（Script.pvf）", func() string { return a.info.Get().PVFPath }, "选择 PVF", a.choosePVF, nil)
				a.pathRow("客户端贴图（ImagePacks2）", func() string { return a.info.Get().ClientDir }, "选择贴图目录", a.chooseClient, func() {
					if err := a.p.ClearClient(); err != nil {
						a.fail("清除失败", err)
						return
					}
					a.refreshInfo()
					a.reloadDocs()
					a.c.Toast("已清除客户端贴图目录")
				})
				a.pathRow("本地知识库（kb）", func() string {
					in := a.info.Get()
					if in.KBDir != "" {
						return in.KBDir
					}
					if in.KBLoaded && in.KBEmbedded {
						return "内置精简技术库（3,979 篇教程/词典/问答 + Nut API）"
					}
					return ""
				}, "选择外部目录", a.chooseKB, func() {
					if a.info.Peek().KBDir == "" {
						a.c.Toast("当前已在使用内置知识库")
						return
					}
					if err := a.p.ClearKB(); err != nil {
						a.fail("恢复内置知识库失败", err)
						return
					}
					a.refreshInfo()
					a.c.Toast("已切回内置知识库")
				})
				a.pathRow("参考 PVF（只读对比/搬运）", func() string { return a.info.Get().RefPVFPath }, "选择参考 PVF", a.chooseRef, func() {
					a.bg(func() func() {
						err := a.p.ClearRef()
						return func() {
							if err != nil {
								a.fail("卸载参考 PVF 失败", err)
								return
							}
							a.refreshInfo()
							a.reloadDocs()
							a.c.Toast("已卸载参考 PVF")
						}
					})
				})

				ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
				ui.Row().Style(s.Width(s.Fill), s.Gap(16), s.Align(s.Center), s.Wrap(true)).Children(func() {
					ui.Text("字符编码").Style(stMuted, s.Width(176), s.NoShrink(true))
					encSig := ui.NewSignal(string(a.p.Config().Encoding))
					if encSig.Peek() == "" {
						encSig.Set(string(pvf.EncodingAuto))
					}
					encs := []string{"auto", "tw", "cn", "kr", "jp", "utf8"}
					ui.SelectNamed(encSig, encs, func(v string) string {
						switch v {
						case "auto":
							return "自动识别（推荐）"
						case "tw":
							return "TW / Big5（台服 70 端）"
						case "cn":
							return "CN / GBK（国服简体）"
						case "kr":
							return "KR / CP949（韩服）"
						case "jp":
							return "JP / Shift-JIS（日服）"
						case "utf8":
							return "UTF-8"
						default:
							return v
						}
					}).Label("字符编码").Style(s.Width(220))
					ui.Button("按所选编码重新加载").OnClick(func() {
						in := a.info.Get()
						if in.PVFPath == "" {
							a.c.Toast("请先打开一个 PVF")
							return
						}
						enc, err := pvf.ParseEncoding(encSig.Peek())
						if err != nil {
							a.fail("无效编码", err)
							return
						}
						a.openPVF(in.PVFPath, func() error {
							return a.p.OpenPVFWith(in.PVFPath, in.RefPVFPath, in.SessionDir, enc)
						}, true)
					})
				})

				ui.Column().Style(s.Width(s.Fill), s.Gap(4), s.Padding(4, 0, 0, 0)).Children(func() {
					ui.Text("配置文件："+a.p.ConfigPath()).Style(stSmall, stMono).Selectable()
					ui.Text(func() string {
						sd := a.info.Get().SessionDir
						if sd == "" {
							return "暂存目录：尚未打开 PVF"
						}
						return "暂存目录：" + sd
					}).Style(stSmall, stMono).Selectable()
				})
			})

			a.aradSettings(card)

			ui.Column().Style(card).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12), s.Wrap(true)).Children(func() {
					ui.Column().Style(s.Gap(2)).Children(func() {
						ui.Text("内置 MCP 服务（AI Agent 接入）").Style(s.FontSize(16), s.FontWeight(s.Semibold))
						ui.Text("Agent 直接操作当前打开的 PVF 与暂存区，改动实时同步到界面。同一端口还提供 REST API 与 pvfUtility 兼容接口。").Style(stSmall)
					})
					ui.Show(m.running, func() {
						ui.Button("停止 MCP 服务").OnClick(a.stopMCP)
					}, func() {
						ui.PrimaryButton("启动 MCP 服务").OnClick(a.startMCP)
					})
				})

				ui.Row().Style(s.Width(s.Fill), s.Gap(14), s.Align(s.Center), s.Wrap(true)).Children(func() {
					ui.Text("状态").Style(stMuted)
					ui.Text(func() string {
						if m.running.Get() {
							mode := ""
							if m.readOnly.Get() {
								mode = "（只读）"
							}
							return "● 运行中  " + m.endpoint.Get() + mode
						}
						return "○ 未启动"
					}).Style(s.FontWeight(s.Semibold), s.TextColor(func() s.Color {
						if m.running.Get() {
							return colMCPOn
						}
						return s.Palette.TextMuted
					}))
					ui.Spacer()
					ui.Text("监听地址").Style(stMuted)
					ui.SelectNamed(m.host, []string{"127.0.0.1", "0.0.0.0"}, func(v string) string {
						if v == "0.0.0.0" {
							return "局域网 / 所有网卡 (0.0.0.0)"
						}
						return "仅本机 (127.0.0.1)"
					}).Disabled(m.running).Label("监听地址").Style(s.Width(210)).OnChange(func() {
						if err := a.p.SetMCPServerConfig(a.currentMCPSettings()); err != nil {
							a.fail("保存设置失败", err)
						}
					})
					ui.Text("端口").Style(stMuted)
					ui.TextInput(m.portText).Disabled(m.running).Label("MCP 端口").Style(s.Width(84))
				})

				ui.Row().Style(s.Width(s.Fill), s.Gap(16), s.Align(s.Center), s.Wrap(true)).Children(func() {
					ui.Checkbox(m.auto, "启动程序时自动开启服务").OnChange(func() {
						if err := a.p.SetMCPServerConfig(a.currentMCPSettings()); err != nil {
							a.fail("保存设置失败", err)
						}
					})
					ui.Checkbox(m.readOnly, "只读模式（禁止外部写入/删除）").Disabled(m.running).OnChange(func() {
						if err := a.p.SetMCPServerConfig(a.currentMCPSettings()); err != nil {
							a.fail("保存设置失败", err)
						}
					})
				})

				ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
						ui.Text("API Token").Style(stMuted, s.NoShrink(true))
						ui.TextInput(m.token).
							Disabled(m.running).
							Placeholder("本机可选；监听 0.0.0.0（局域网访问）时必填").
							Label("API Token").
							Style(s.Grow(1), s.MinWidth(220))
						ui.Button("生成随机 Token").Disabled(m.running).OnClick(func() {
							tok := generateAPIToken()
							if tok == "" {
								a.fail("生成失败", fmt.Errorf("无法读取随机源"))
								return
							}
							m.token.Set(tok)
							_ = a.p.SetMCPServerConfig(a.currentMCPSettings())
							if a.c != nil {
								a.c.Toast("已生成并保存随机 Token")
							}
						}).Style(s.NoShrink(true))
						ui.Button("复制 Token").Disabled(func() bool { return strings.TrimSpace(m.token.Get()) == "" }).OnClick(func() {
							a.copySnippet(" API Token", strings.TrimSpace(m.token.Peek()))
						}).Style(s.NoShrink(true))
						ui.Button("清空").Disabled(func() bool { return m.running.Get() || strings.TrimSpace(m.token.Get()) == "" }).OnClick(func() {
							m.token.Set("")
							_ = a.p.SetMCPServerConfig(a.currentMCPSettings())
						}).Style(s.NoShrink(true))
					})
					ui.Text("修改监听地址、端口、Token 或只读模式前请先停止服务；切换为 0.0.0.0 时必须配置 Token，下方接入示例会自动带上鉴权头。").Style(stSmall)
				})

				ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center), s.Wrap(true)).Children(func() {
						ui.Text("CORS 允许来源").Style(stMuted, s.NoShrink(true))
						ui.TextInput(m.originsText).
							OnSubmit(a.applyMCPOrigins).
							Placeholder("留空仅限本机，* 允许全部，多个用逗号分隔").
							Label("MCP CORS 允许来源").
							Style(s.Grow(1), s.MinWidth(240))
						ui.Button("应用 CORS").OnClick(a.applyMCPOrigins).Style(s.NoShrink(true))
					})
					ui.Text("默认留空仅允许本机（localhost / 127.0.0.1 / ::1）及无 Origin 的桌面 Agent；填写 * 允许任意来源，或用逗号列出允许的 Origin（实时生效）。").Style(stSmall)
				})

				ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))

				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12), s.Wrap(true)).Children(func() {
					ui.Segmented(m.snippet, "HTTP 实时模式（推荐）", "Stdio 独立进程模式", "REST / pvfUtility").Label("接入方式")
					ui.Row().Style(s.Gap(8)).Children(func() {
						for i := range 2 {
							ui.Button(func() string { return a.snippets(m.snippet.Get())[i].button }).OnClick(func() {
								sn := a.snippets(m.snippet.Peek())[i]
								a.copySnippet(sn.name, sn.text)
							})
						}
					})
				})

				ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Radius(6), s.Background(colCard),
					s.BorderWidth(1), s.BorderColor(colCardLine), s.Gap(8)).Children(func() {
					ui.Text(func() string { return a.snippets(m.snippet.Get())[0].text }).
						Style(stMono, s.FontSize(12), s.LineHeight(1.55), s.Width(s.Fill)).Selectable()
					ui.Text(func() string {
						sn := a.snippets(m.snippet.Get())[1]
						return sn.title + sn.text
					}).Style(stSmall, stMono, s.Width(s.Fill)).Selectable()
				})
			})

			ui.Column().Style(card).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
					ui.Text("最近 Agent / API 调用记录").Style(s.FontSize(15), s.FontWeight(s.Semibold))
					ui.Button("清空记录").OnClick(func() { m.logs.Set(nil) }).Disabled(func() bool { return len(m.logs.Get()) == 0 })
				})
				ui.Dynamic(func() {
					entries := m.logs.Get()
					if len(entries) == 0 {
						ui.Text("尚无调用记录。启动内置 MCP 服务后，每次 Agent 工具调用与 API 请求会实时显示在这里。").Style(stSmall)
						return
					}
					ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
						limit := min(len(entries), 25)
						for _, e := range entries[:limit] {
							statusText, statusCol := "成功", colMCPOn
							if !e.OK {
								statusText, statusCol = "失败", colMCPErr
							}
							ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Padding(4, 8), s.Radius(4), s.Background(colCard)).Children(func() {
								ui.Text(e.Time.Format("15:04:05")).Style(stSmall, stMono, s.NoWrap(true))
								ui.Text(statusText).Style(s.FontSize(12), s.TextColor(statusCol), s.NoWrap(true))
								ui.Text(e.Tool).Style(stMono, s.FontSize(12), s.FontWeight(s.Medium), s.NoWrap(true))
								ui.Text(e.Duration.Round(1000000).String()).Style(stSmall, stMono, s.NoWrap(true))
								if e.Err != "" {
									ui.Text(e.Err).Style(s.FontSize(12), s.TextColor(colMCPErr), s.Grow(1), stOneLine).Tooltip(e.Err)
								}
							})
						}
					})
				})
			})
		})
	})
}

func (a *App) pathRow(label string, val func() string, btnLabel string, pick func(), clear func()) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
		ui.Text(label).Style(stMuted, s.Width(176), s.NoShrink(true))
		ui.Box().Style(s.Grow(1), s.MinWidth(0), s.Padding(6, 10), s.Radius(5),
			s.Background(colCard), s.BorderWidth(1), s.BorderColor(colCardLine)).Children(func() {
			ui.Text(func() string {
				if v := val(); v != "" {
					return v
				}
				return "（未设置）"
			}).Style(stOneLine, s.FontSize(12), s.TextColor(func() s.Color {
				if val() != "" {
					return s.Palette.Text
				}
				return s.Palette.TextMuted
			})).Tooltip(val)
		})
		ui.Button(btnLabel).OnClick(pick).Style(s.NoShrink(true))
		if clear != nil {
			ui.Button("清除").OnClick(clear).Disabled(func() bool { return val() == "" }).Style(s.NoShrink(true))
		}
	})
}
