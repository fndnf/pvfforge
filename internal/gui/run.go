package gui

import (
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"pvfforge/internal/app"
	"pvfforge/internal/presenter"
	"pvfforge/internal/pvf"
)

type Flags struct {
	PVF, Ref, Client, KB, Session string
	Encoding                      pvf.Encoding
}

func Resolve(cfg app.Config, f Flags) Startup {
	st := Startup{
		PVF: cfg.PVFPath, Ref: cfg.RefPVFPath, Client: cfg.ClientDir, KB: cfg.KBDir,
		Session: cfg.SessionDir, Encoding: cfg.Encoding,
	}
	if f.PVF != "" && filepath.Clean(f.PVF) != filepath.Clean(cfg.PVFPath) {
		st.Session, st.Encoding = "", pvf.EncodingAuto
	}
	for _, o := range []struct {
		to   *string
		from string
	}{{&st.PVF, f.PVF}, {&st.Ref, f.Ref}, {&st.Client, f.Client}, {&st.KB, f.KB}, {&st.Session, f.Session}} {
		if o.from != "" {
			*o.to = o.from
		}
	}
	if f.Encoding != "" {
		st.Encoding = f.Encoding
	}
	if st.Encoding == "" {
		st.Encoding = pvf.EncodingAuto
	}
	return st
}

func Run(f Flags) error {
	cfg := app.LoadConfig("")
	p := presenter.New(app.New(cfg, ""))
	var a *App
	mygo.App.SetName("PvfForge")
	mygo.App.SetLanguages("zh-Hans")
	mygo.App.WhenReady(func() {
		_ = mygo.App.Dock.SetIcon(appIconMacPNG)
		mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
			{Role: mygo.RoleAppMenu}, {Role: mygo.RoleEditMenu}, {Role: mygo.RoleWindowMenu},
		}))
		var win *mygo.Window
		a = New(p, Resolve(cfg, f), nativeDialogs{window: func() *mygo.Window { return win }})
		a.reveal = func(path string) { mygo.Shell.ShowItemInFolder(path) }
		a.copyText = func(text string) error { return mygo.Clipboard.Write(transfer.TextData(text)) }
		win = mygo.NewWindow(mygo.WindowOptions{
			Title: "PvfForge", Width: 1360, Height: 860, MinWidth: 1040, MinHeight: 640,
			BackgroundColor: "#0D0F14", StateKey: "main", Content: ui.View(a.View),
		})
		_ = win.SetIcon(appIconCompactPNG)
		leave := false
		win.OnClose(func(e *mygo.CloseEvent) {
			if leave {
				a.stopMCP()
				return
			}
			if a.c != nil && len(a.drafts()) > 0 {
				e.PreventDefault()
				a.guardDrafts("退出", func() {
					a.stopMCP()
					leave = true
					win.Close()
				})
				return
			}
			a.stopMCP()
		})
	})
	err := mygo.App.Run()

	closed := make(chan struct{})
	go func() {
		if a != nil {
			a.arad.cancel()
			a.arad.work.Wait()
		}
		_ = p.Close()
		close(closed)
	}()
	select {
	case <-closed:
	case <-time.After(2 * time.Second):
	}
	return err
}

type nativeDialogs struct{ window func() *mygo.Window }

func (d nativeDialogs) OpenFile(title, kind string, exts ...string) (string, error) {
	return first(mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: d.window(), Title: title, Filters: []mygo.FileFilter{{Name: kind, Extensions: exts}},
	}))
}

func (d nativeDialogs) OpenDir(title string) (string, error) {
	return first(mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: d.window(), Title: title, Directory: true}))
}

func (d nativeDialogs) SaveFile(title, suggested, kind string, exts ...string) (string, error) {
	return mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent: d.window(), Title: title, DefaultPath: suggested, CreateDirectories: true,
		Filters: []mygo.FileFilter{{Name: kind, Extensions: exts}},
	})
}

func first(paths []string, err error) (string, error) {
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return paths[0], nil
}
