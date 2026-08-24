// Package well models the geothermal well input document and renders the
// separator report.
//
// The document schema is intentionally small: a well name, the wellhead
// specific enthalpy, the total mass flow, and the separator pressure. The
// flash physics live in the flash package; this package owns the file format
// and the textual/JSON presentation of results.
//
// Schema (JSON):
//
//	{
//	  "name": "well-180c",
//	  "wellhead_enthalpy": 725.0,
//	  "total_mass_flow": 50.0,
//	  "separator_pressure": 0.2,
//	  "clamp_quality": false
//	}
package well

// SchemaVersion is the document layout version understood by this loader.
const SchemaVersion = 1

// DefaultSeparatorPressure is used by document builders that omit the field.
// It is intentionally outside the covered saturation span so an omitted
// pressure is caught as invalid rather than silently accepted.
const DefaultSeparatorPressure = 0.0
