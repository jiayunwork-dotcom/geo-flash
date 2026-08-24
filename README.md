# geo-flash

`geo-flash` is a command-line calculator for a single-stage geothermal flash
separator. You give it the wellhead stream enthalpy, the total mass flow, and
the separator pressure; it reports the steam quality (flash fraction), the
steam mass flow, and the separated brine temperature.

The model is a pure water/steam enthalpy balance. It is not a multi-component
or compositional flash and uses no equation-of-state K-values: it works
directly from a pinned saturation table for water between 0.1 MPa and 2.0 MPa.

## How the calculation works

The separator enthalpy balance is:

    h_w = (1 - x) * h_f(P) + x * h_g(P)
    x   = (h_w - h_f(P)) / (h_g(P) - h_f(P))

where `h_w` is the wellhead specific enthalpy, `h_f(P)` and `h_g(P)` are the
saturated liquid and vapour enthalpies at the separator pressure `P`, and `x`
is the steam mass fraction leaving the separator. The brine leaving the
separator is saturated liquid, so its temperature is the saturation temperature
at `P`.

Three consequences always hold:

- If the wellhead enthalpy equals the saturated liquid enthalpy at the
  separator pressure, the quality is zero (nothing flashes).
- Raising only the wellhead enthalpy raises the quality.
- Raising only the separator pressure lowers the quality, because `h_f` rises
  and the latent heat changes.

## Usage

Build the binary:

    go build -o geo-flash .

Run a separator case from the bundled example:

    ./geo-flash sep example/well-180c.json

The example describes a roughly 180 C saturated well; lowering the pressure
across the separator produces a single-digit to low-double-digit quality. The
output looks like:

    well:        well-180c
    separator P:  0.2000 MPa
    wellhead h:   725.000 kJ/kg
    total flow:   50.000 kg/s
    flash x:      0.1001
    steam flow:   5.0050 kg/s
    brine temp:   120.21 C

Machine-readable output is available with `-json`:

    ./geo-flash sep -json example/well-180c.json

## Input document

The `sep` subcommand reads a JSON document:

| field | meaning | unit |
|-------|---------|------|
| `name` | label for the report | text |
| `wellhead_enthalpy` | inlet specific enthalpy | kJ/kg |
| `total_mass_flow` | inlet mass flow | kg/s |
| `separator_pressure` | absolute separator pressure | MPa |
| `clamp_quality` | pin out-of-range quality into [0,1] | bool |

The `clamp_quality` flag defaults to false. When false, an inlet enthalpy that
would push the quality outside [0,1] (or a separator pressure outside the
0.1-2.0 MPa table) is reported as an error with a non-zero exit code. When
true, the quality is clamped.

Pressure may also be given in `kPa` or `bar` using an optional
`pressure_unit` key; values are normalised to MPa.

## Failure modes

The tool fails loudly rather than printing silent wrong numbers:

- A separator pressure of zero or outside 0.1-2.0 MPa is rejected.
- An inlet enthalpy that makes the quality leave [0,1] is rejected (unless
  clamping is enabled).
- A malformed or missing input file is reported with the offending field.

All errors are written to stderr and the process exits non-zero.

## Building and testing

    go build ./...
    go test ./...

The saturation table and the flash kernel live under `internal/`, keeping the
physics separate from the command-line wiring in `main.go`.

## License

See LICENSE.
