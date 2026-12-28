package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"pvfforge/internal/mcp/ops"
)

func (e *env) showText(r *ops.ReadResult, err error) error {
	if err == nil && r.Note != "" && !e.json {
		fmt.Fprintf(e.stderr, "pvfforge: %s: %s\n", r.Path, r.Note)
	}
	return show(e, printText)(r, err)
}

func setupANI(fs *flag.FlagSet) func(*env, []string) error {
	var r ops.ANIRequest
	fs.Var(intFlag[int]{&r.RenderFrame}, "render-frame", "render the frame with this `index`, counted from 0")
	out := fs.String("out", "", "PNG `file` to write the rendered frame to")
	return func(e *env, args []string) (err error) {
		if r.Path, err = exactly(args, "a path"); err != nil {
			return err
		}
		switch {
		case (r.RenderFrame != nil) != (*out != ""):
			return usagef("--render-frame and --out go together")
		case r.RenderFrame != nil && *r.RenderFrame < 0:
			return usagef("--render-frame must not be negative")
		}
		ani, err := e.ses.ANI(r)
		if err != nil {
			return err
		}
		res := struct {
			*ops.ANIResult
			OutputPath string `json:"output_path,omitempty"`
		}{ANIResult: ani}
		if r.RenderFrame != nil {
			if ani.RenderError != "" {
				return errors.New(ani.RenderError)
			}
			if res.OutputPath, err = writePNG(*out, ani.Render.PNG); err != nil {
				return err
			}
		}
		return e.emit(res, func(w io.Writer) {
			printANI(w, ani)
			if f := ani.Render; f != nil {
				fmt.Fprintf(w, "\n%s: frame %d, %dx%d at %d,%d\n", res.OutputPath, f.FrameIndex, f.Width, f.Height, f.OffsetX, f.OffsetY)
			}
		})
	}
}

func printANI(w io.Writer, a *ops.ANIResult) {
	field(w, "Path", "%s", a.Path)
	field(w, "Format", "%s", a.Format)
	field(w, "Frames", "%d, %d ms", a.FrameCount, a.DurationMs)
	field(w, "Loop", "%t", a.Loop)
	block(w, "Images", a.Images)
	fmt.Fprintf(w, "\n%s", a.Text)
}

func setupNPKList(fs *flag.FlagSet) func(*env, []string) error {
	r := ops.NPKListRequest{}
	fs.StringVar(&r.Filter, "filter", "", "`text` contained in the image path or the NPK file name")
	pageFlags(fs, &r.Limit, &r.Offset, "100")
	return func(e *env, args []string) error {
		if err := none(args); err != nil {
			return err
		}
		if r.Limit <= 0 {
			r.Limit = 100
		}
		return show(e, printNPKList)(e.ses.NPKList(r))
	}
}

func printNPKList(w io.Writer, r *ops.NPKListResult) {
	for _, m := range r.Images {
		fmt.Fprintf(w, "%5d frames %10d bytes  %s  %s", m.Frames, m.Size, m.Path, m.NPK)
		if m.Shadowed {
			fmt.Fprint(w, " (shadowed)")
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintf(w, "%d of %d images in %d of %d NPK files\n", len(r.Images), r.Total, r.NPKMatch, r.NPKCount)
	printSomeWarnings(w, r.Warnings)
}

func setupNPKExport(fs *flag.FlagSet) func(*env, []string) error {
	var r ops.IconRequest
	fs.Var(intFlag[int]{&r.FrameIndex}, "frame", "frame `index` (default 0)")
	out := fs.String("out", "", "PNG `file` to write")
	return func(e *env, args []string) (err error) {
		if r.IconPath, err = exactly(args, "an image path"); err != nil {
			return err
		}
		if *out == "" {
			return usagef("--out is required")
		}
		return e.exportIcon(r, *out)
	}
}
