// Command geo-flash is a single-stage geothermal flash separator calculator.
//
// Usage:
//
//	geo-flash sep <well.json>
//
// It reads a well document, evaluates the enthalpy flash balance at the stated
// separator pressure, and prints the steam quality, steam mass flow, and the
// separated brine temperature. Illegal input is reported on stderr with a
// non-zero exit code.
package main

import (
	"fmt"
	"os"

	"geo-flash/internal/cli"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: geo-flash <subcommand> [args]")
		fmt.Fprintln(os.Stderr, "subcommands:")
		fmt.Fprintln(os.Stderr, "  sep <well.json>   run single-stage flash separator")
		os.Exit(2)
	}
	if err := cli.Dispatch(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "geo-flash:", err)
		os.Exit(1)
	}
}
