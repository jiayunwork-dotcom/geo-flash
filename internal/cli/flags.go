package cli

// flags centralises the command-line option names and their help text so the
// `sep` subcommand and any future subcommands share one vocabulary. Keeping
// them here means the parser in run.go and help output stay in sync.

const (
	// FlagJSON switches the report from plain text to JSON.
	FlagJSON = "json"
	// FlagClamp is not exposed on the CLI; document clamping lives in the JSON
	// file. It is listed here so help text can mention it.
	FlagClamp = "clamp_quality"
)

// HelpText returns the multi-line usage string for the sep subcommand.
func HelpText() string {
	return "" +
		"geo-flash sep <well.json> [flags]\n" +
		"  -json   emit the result as JSON instead of plain text\n" +
		"  the well document may set \"clamp_quality\": true to pin an\n" +
		"  out-of-range quality into [0,1] instead of failing\n"
}

// NamedFlags returns the set of recognised long flag names.
func NamedFlags() []string {
	return []string{FlagJSON}
}
