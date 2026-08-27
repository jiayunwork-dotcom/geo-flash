# geo-flash

`geo-flash` is a single-stage geothermal flash separator calculator. It is
delivered as a headless HTTP service and a small CLI; it serves no web frontend.

You give it the wellhead stream enthalpy, the total mass flow, and the
separator pressure; it reports the steam quality (flash fraction), the steam
mass flow, and the separated brine temperature.

The model is a pure water/steam enthalpy balance. It is not a multi-component
or compositional flash and uses no equation-of-state K-values: it works
directly from a pinned saturation table for water between 0.1 MPa and 2.0 MPa.
The table also carries saturation entropy and specific volume so flashed steam
can drive an isentropic turbine expansion, and brine temperature after flash
can be inverted back to pressure. Silica in the feed is concentrated into the
brine as steam leaves; the service compares that brine concentration with
amorphous silica solubility at the brine temperature.

## How the calculation works

The separator enthalpy balance is:

    h_w = (1 - x) * h_f(P) + x * h_g(P)
    x   = (h_w - h_f(P)) / (h_g(P) - h_f(P))

where `h_w` is the wellhead specific enthalpy, `h_f(P)` and `h_g(P)` are the
saturated liquid and vapour enthalpies at the separator pressure `P`, and `x`
is the steam mass fraction leaving the separator. The brine leaving the
separator is saturated liquid, so its temperature is the saturation temperature
at `P`. Multi-stage trains feed each later stage with that saturated brine;
steam plus final brine mass closes, and steam enthalpies plus the last brine
enthalpy recover the inlet enthalpy.

Three consequences always hold:

- If the wellhead enthalpy equals the saturated liquid enthalpy at the
  separator pressure, the quality is zero (nothing flashes).
- Raising only the wellhead enthalpy raises the quality.
- Raising only the separator pressure lowers the quality, because `h_f` rises
  and the latent heat changes.

## HTTP API

```
go run . serve -addr :8080
```

`POST /api/sep` evaluates a separator case:

```
{
  "name": "well-180c",
  "wellhead_enthalpy": 725.0,
  "total_mass_flow": 50.0,
  "separator_pressure": 0.2,
  "clamp_quality": false
}
```

`POST /api/sat` looks up saturation properties at a pressure in MPa:

```
{"pressure": 0.2}
```

`POST /api/train` evaluates a strictly decreasing multi-stage flash train:

```
{"wellhead_enthalpy": 725.0, "total_mass_flow": 50.0, "pressures": [0.5, 0.2]}
```

`POST /api/turbine` flashes then expands dry steam isentropically to a lower
condenser pressure.

`POST /api/silica` flashes then concentrates feed silica into the brine.

`GET /api/health` returns `{"status":"ok"}`.

Invalid inputs (pressure outside 0.1-2.0 MPa, enthalpy that drives quality
outside [0,1] unless clamping is enabled) return HTTP 422.

## CLI usage

```
go build -o geo-flash .
./geo-flash sep example/well-180c.json
./geo-flash sep -json example/well-180c.json
```

The example describes a roughly 180 C saturated well; lowering the pressure
across the separator produces a single-digit to low-double-digit quality.

| field | meaning | unit |
|-------|---------|------|
| `name` | label for the report | text |
| `wellhead_enthalpy` | inlet specific enthalpy | kJ/kg |
| `total_mass_flow` | inlet mass flow | kg/s |
| `separator_pressure` | absolute separator pressure | MPa |
| `clamp_quality` | pin out-of-range quality into [0,1] | bool |

The `clamp_quality` flag defaults to false. When false, an inlet enthalpy that
would push the quality outside [0,1] (or a separator pressure outside the
0.1-2.0 MPa table) is reported as an error. When true, the quality is clamped.

## Building and testing

```
go build ./...
go test ./...
```

Module targets Go 1.21.

## License

See LICENSE.
