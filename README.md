# grashof-nc

grashof-nc is a Go vertical-plate natural convection calculator. It computes
Grashof, Prandtl, Rayleigh, flow regime, Nusselt number, and heat transfer
coefficient for a heated vertical plate. Ideal-gas expansion coefficients are
derived from film temperature when not supplied explicitly. The service is
available through HTTP JSON endpoints and CLI subcommands with no web page.

## Usage

Run the HTTP server:

```bash
go run . serve -addr :8080
```

Evaluate from the command line:

```bash
go run . ra -H 2 -T_w 313.15 -T_inf 293.15 -nu 1.568e-5 -alpha 2.22e-5 -k 0.02624
go run . nu -H 2 -T_w 313.15 -T_inf 293.15 -nu 1.568e-5 -alpha 2.22e-5 -k 0.02624
```

Run the wall example:

```bash
go run . example -file example/wall-2m.json
```

The 2 m plate with 20 K temperature difference is evaluated and its regime is
reported.

## HTTP API

```text
POST /api/ra  {"H":2,"T_w":313.15,"T_inf":293.15,"nu":1.568e-5,"alpha":2.22e-5,"k":0.02624}
POST /api/nu  {"H":2,"T_w":313.15,"T_inf":293.15,"nu":1.568e-5,"alpha":2.22e-5,"k":0.02624}
GET  /health
```

Non-positive height, viscosity, diffusivity, conductivity, or expansion
coefficient return an error body with HTTP 400.

## Correlations

- `Gr = g*beta*deltaT*H^3/nu^2`
- `Ra = Gr*Pr`
- Laminar: `Nu = 0.59*Ra^(1/4)`
- Turbulent: `Nu = 0.10*Ra^(1/3)`

## Code Layout

```text
internal/nc       Gr/Ra/Nu core and validation
internal/air      dry-air property fits
internal/fluid    air/water/oil fluid properties
internal/regime   transition heights and regime scans
internal/analysis height/delta scans and statistics
internal/table    result tables and CSV
internal/verify   H^3, delta, regime checks
internal/server   HTTP handlers and JSON responses
internal/cli      subcommand parsing and terminal output
example/          offline scenario JSON files
```

## Build and Test

```bash
export GOTOOLCHAIN=local CGO_ENABLED=0
go build ./...
go test ./...
```

The Dockerfile builds the server binary and starts it on port 8080.
