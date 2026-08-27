package cli

const (
	FlagJSON  = "json"
	FlagClamp = "clamp_quality"
)

func HelpText() string {
	return "" +
		"geo-flash sep <well.json> [flags]\n" +
		"  -json   emit the result as JSON instead of plain text\n" +
		"  the well document may set \"clamp_quality\": true to pin an\n" +
		"  out-of-range quality into [0,1] instead of failing\n"
}

func NamedFlags() []string {
	return []string{FlagJSON}
}
