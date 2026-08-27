package main

import (
	"flag"
	"fmt"
	"os"

	"geo-flash/internal/api"
	"geo-flash/internal/cli"
)

func main() {
	if len(os.Args) < 2 {
		usage(os.Stderr)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "sep":
		err = cli.Dispatch(os.Args[1:], os.Stdout)
	case "serve":
		err = runServe(os.Args[2:])
	case "help", "-h", "--help":
		usage(os.Stdout)
		return
	default:
		fmt.Fprintf(os.Stderr, "geo-flash: unknown subcommand %q\n\n", os.Args[1])
		usage(os.Stderr)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "geo-flash:", err)
		os.Exit(1)
	}
}

func usage(w *os.File) {
	fmt.Fprintln(w, `usage: geo-flash <subcommand> [args]

subcommands:
  sep <well.json>        run single-stage flash separator
  serve [-addr :8080]    start the HTTP API server`)
}

func runServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := fs.String("addr", ":8080", "listen address")
	if err := fs.Parse(args); err != nil {
		return err
	}
	srv := api.New(api.Config{Addr: *addr})
	fmt.Fprintf(os.Stderr, "geo-flash: listening on %s\n", *addr)
	return srv.ListenAndServe()
}
