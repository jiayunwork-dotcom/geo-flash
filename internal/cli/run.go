// Package cli wires the flash kernel to the command line. It keeps the os.Args
// parsing and output formatting out of main so the behaviour can be exercised
// without a process boundary.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"geo-flash/internal/flash"
	"geo-flash/internal/well"
)

// ErrUsage is returned when the command line cannot be parsed.
var ErrUsage = errors.New("cli: bad usage")

// RunSep executes the `sep` subcommand. It reads the well document at path,
// evaluates the flash balance, and writes either plain text or JSON to w.
func RunSep(args []string, w io.Writer) error {
	fs := flag.NewFlagSet("sep", flag.ContinueOnError)
	jsonOut := fs.Bool("json", false, "emit JSON instead of plain text")
	if err := fs.Parse(args); err != nil {
		return errors.Join(ErrUsage, err)
	}
	if fs.NArg() < 1 {
		return fmt.Errorf("%w: sep requires a well document path", ErrUsage)
	}
	path := fs.Arg(0)

	doc, err := well.Load(path)
	if err != nil {
		return err
	}
	return runDoc(doc, *jsonOut, w)
}

// runDoc evaluates a loaded document and writes the report.
func runDoc(doc well.Document, jsonOut bool, w io.Writer) error {
	mode := flash.ModeError
	if doc.ClampQuality {
		mode = flash.ModeClamp
	}
	res, err := flash.Evaluate(flash.Input{
		WellheadEnthalpy:  doc.WellheadEnthalpy,
		SeparatorPressure: doc.SeparatorPressure,
		TotalMassFlow:     doc.TotalMassFlow,
		Mode:              mode,
	})
	if err != nil {
		return err
	}
	summary := well.Summary{
		Name:      doc.Name,
		Quality:   res.Quality,
		SteamFlow: res.SteamFlow,
		BrineTemp: res.BrineTemp,
		Pressure:  res.SeparatorPressure,
		Enthalpy:  res.WellheadEnthalpy,
		TotalFlow: doc.TotalMassFlow,
	}
	if jsonOut {
		b, err := summary.AsJSON()
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintln(w, string(b)); err != nil {
			return err
		}
		return nil
	}
	if _, err := fmt.Fprint(w, summary.Render()); err != nil {
		return err
	}
	return nil
}

// Dispatch routes the top-level subcommand. Unknown subcommands return
// ErrUsage.
func Dispatch(argv []string, w io.Writer) error {
	if len(argv) < 1 {
		return fmt.Errorf("%w: missing subcommand", ErrUsage)
	}
	switch argv[0] {
	case "sep":
		return RunSep(argv[1:], w)
	case "help", "-h", "--help":
		_, err := fmt.Fprintln(w, "usage: geo-flash sep <well.json>")
		return err
	default:
		return fmt.Errorf("%w: unknown subcommand %q", ErrUsage, argv[0])
	}
}
