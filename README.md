# OWON XDM1041

[Русская документация](README.ru.md) · [SCPI reference](docs/XDM1041-SCPI.pdf) · [Apache-2.0](LICENSE)

Go driver for the OWON XDM1041 bench multimeter. Requires Go 1.23.3 or later.

```sh
go get github.com/blues-alex/xdm1041@v0.1.0
```

## Read a meter in its current configuration

```go
import "github.com/blues-alex/xdm1041"

func read(port xdm1041.SerialDevice) (string, float64, error) {
    meter := &xdm1041.XDM1041{Device: port}
    id, err := meter.Query("*IDN?")
    if err != nil { return "", 0, err }
    value, err := meter.GetValue()
    return id, value, err
}
```

The caller opens and closes the port. Use one session per port, clear stale input before use and set a finite read timeout. The tested setup uses 115200 baud and a 2 s read timeout. `SerialDevice` requires `Read`, `Write`, `Close` and `ReadMessage`; SCPI replies are assembled from `Read` until LF. A timeout must return an error or `(0, nil)`.

`Query` keeps one query and its reply together. `GetValue` reads `MEAS?` in the current function and range. After a failed transfer or incomplete reply, reopen the port, clear its input and create a new session.

## Configuration and paired measurements

`NewXDM1041(port)` validates `*IDN?`, sets medium rate and enables remote control. To check multiple serial numbers before changing settings, use the `Query` pattern above on each meter first. Use `SetLocalControll()` to return front-panel control. Restore the required range and rate separately.

**Check wiring, terminals and instrument limits before switching functions.** The paired methods require a bench wired for both measurements. Each reads current first, then voltage, checking the function, fixed range and autorange status. Discard partial results on error. A successful pair leaves the meter in voltage mode.

| Method | Current → voltage | Settling per switch |
|---|---|---|
| `GetMeasureVA_DC()` | DC 10 A → 50 V | 3 s |
| `MeasureFastVA()` | DC 10 A → 50 V | 1.8 s, requires `RATE F` |
| `MeasureACRMS()` | AC 10 A → 500 V | 2.2 s, requires `RATE F` |

`Measure.Power()` returns DC watts. `MeasureACRMS()` returns `(volts, amps, error)`; the product of RMS readings gives apparent power in VA. Readings are sequential, so keep the load steady. The fast intervals were checked on firmware V4.2.0 (DC) and V4.3.0 (AC). Validate them on your setup.

Run `go test -race ./...` and `go vet ./...` without hardware. Tests simulate serial replies and retain the settling delays.
