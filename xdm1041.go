// Package xdm1041 drives the OWON XDM1041 over a line-oriented SCPI connection.
package xdm1041

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Set a finite read timeout on the transport before using it. Read must return
// (0, nil) or an error on timeout. One session must own the port exclusively.
type SerialDevice interface {
	Write([]byte) (int, error)
	ReadMessage() ([]byte, error)
	Read([]byte) (int, error)
	Close() error
}

type XDM1041 struct {
	Device        SerialDevice
	MeasuresSpeed string
	MeasuresRange string
	ControlMode   string
	Identity      string

	mu sync.Mutex
	// SCPI replies have no request ID. After a truncated frame or a failed
	// transfer a delayed reply must never become the next measurement.
	streamErr error
}

type Measure struct {
	VoltageDC float64 `json:"voltage_dc"`
	CurrentDC float64 `json:"current_dc"`
}

// Deprecated: use Measure.
type Meassure = Measure

func (m *Measure) Power() float64 { return m.CurrentDC * m.VoltageDC }

func NewXDM1041(device SerialDevice) (*XDM1041, error) {
	if device == nil {
		return nil, errors.New("nil XDM1041 port")
	}
	x := &XDM1041{Device: device}
	id, err := x.Query("*IDN?")
	if err != nil {
		return nil, err
	}
	fields := strings.Split(id, ",")
	if len(fields) < 2 || !strings.EqualFold(fields[0], "OWON") || !strings.EqualFold(fields[1], "XDM1041") {
		return nil, fmt.Errorf("unexpected XDM1041 identity: %q", id)
	}
	x.Identity = id
	if err := x.SetRateMedium(); err != nil {
		return nil, err
	}
	if err := x.SetRemoteControll(); err != nil {
		return nil, err
	}
	return x, nil
}

func (x *XDM1041) writeLocked(cmd []byte) (int, error) {
	if x.streamErr != nil {
		return 0, x.streamErr
	}
	cmd = bytes.TrimRight(cmd, "\r\n")
	if len(cmd) == 0 || bytes.ContainsAny(cmd, "\r\n") {
		return 0, errors.New("expected one SCPI command line")
	}
	frame := make([]byte, len(cmd)+1)
	copy(frame, cmd)
	frame[len(cmd)] = '\n'
	n, err := x.Device.Write(frame)
	if err == nil && n != len(frame) {
		err = io.ErrShortWrite
	}
	if err != nil {
		x.streamErr = fmt.Errorf("SCPI write %q failed; reopen and clear input: %w", cmd, err)
		return n, x.streamErr
	}
	return n, nil
}

func (x *XDM1041) Write(cmd []byte) (int, error) {
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.writeLocked(cmd)
}

func (x *XDM1041) readLineLocked() (string, error) {
	if x.streamErr != nil {
		return "", x.streamErr
	}
	var line []byte
	var buf [256]byte
	var cause error
	for len(line) < 4096 {
		n, err := x.Device.Read(buf[:])
		line = append(line, buf[:n]...)
		if i := bytes.IndexByte(line, '\n'); i >= 0 {
			if i != len(line)-1 {
				cause = errors.New("unexpected bytes after SCPI reply")
				break
			}
			return strings.TrimSpace(string(line[:i])), nil
		}
		if err != nil {
			cause = err
			break
		}
		if n == 0 {
			cause = os.ErrDeadlineExceeded
			break
		}
	}
	if cause == nil {
		cause = errors.New("oversized SCPI reply")
	}
	x.streamErr = fmt.Errorf("incomplete or unexpected SCPI frame; reopen and clear input: %w", cause)
	return "", x.streamErr
}

func (x *XDM1041) ReadString() string {
	x.mu.Lock()
	defer x.mu.Unlock()
	s, _ := x.readLineLocked()
	return s
}

func (x *XDM1041) queryLocked(cmd string) (string, error) {
	if _, err := x.writeLocked([]byte(cmd)); err != nil {
		return "", err
	}
	s, err := x.readLineLocked()
	if err != nil {
		return "", fmt.Errorf("%s: %w", cmd, err)
	}
	return s, nil
}

// Query sends one SCPI query and reads its complete response atomically.
func (x *XDM1041) Query(cmd string) (string, error) {
	if !strings.HasSuffix(cmd, "?") || strings.ContainsAny(cmd, ";\r\n") {
		return "", errors.New("expected a single SCPI query")
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.queryLocked(cmd)
}

func (x *XDM1041) GetIdentity() string      { s, _ := x.Query("*IDN?"); return s }
func (x *XDM1041) GetRate() string          { s, _ := x.Query("RATE?"); return s }
func (x *XDM1041) GetMeasuresRange() string { s, _ := x.Query("RANGE?"); return s }

// Deprecated: use GetMeasuresRange or Query("RANGE?") for error reporting.
func (x *XDM1041) GetMeassuresRange() string { return x.GetMeasuresRange() }

func (x *XDM1041) setRate(rate string) error {
	if rate != "S" && rate != "M" && rate != "F" {
		return fmt.Errorf("invalid measurement rate %q", rate)
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	_, err := x.writeLocked([]byte("RATE " + rate))
	if err == nil {
		x.MeasuresSpeed = rate
	}
	return err
}
func (x *XDM1041) SetRateSlow() error   { return x.setRate("S") }
func (x *XDM1041) SetRateMedium() error { return x.setRate("M") }
func (x *XDM1041) SetRateFast() error   { return x.setRate("F") }

func (x *XDM1041) GetControll() string { x.mu.Lock(); defer x.mu.Unlock(); return x.ControlMode }
func (x *XDM1041) setControl(mode string) error {
	x.mu.Lock()
	defer x.mu.Unlock()
	_, err := x.writeLocked([]byte("SYST:" + mode))
	if err == nil {
		x.ControlMode = mode
	}
	return err
}
func (x *XDM1041) SetRemoteControll() error { return x.setControl("REM") }
func (x *XDM1041) SetLocalControll() error  { return x.setControl("LOC") }

func (x *XDM1041) setRange(cmd []byte) error {
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.setRangeLocked(cmd)
}
func (x *XDM1041) setRangeLocked(cmd []byte) error {
	if _, err := x.writeLocked(cmd); err != nil {
		return err
	}
	// RANGE? changes before MEAS? has a valid conversion (even zero is a
	// legitimate reading). Allow settling only for actual configuration writes.
	time.Sleep(SWITH_RANGE_TIMEOUT)
	return nil
}

func (x *XDM1041) valueLocked() (float64, error) {
	s, err := x.queryLocked("MEAS?")
	if err != nil {
		return 0, err
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("MEAS?: %w", err)
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("non-finite MEAS? value %q", s)
	}
	return v, nil
}
func (x *XDM1041) GetValue() (float64, error) {
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.valueLocked()
}

func (x *XDM1041) measureOnRangeLocked(cmd, function, expectedRange string, settling time.Duration) (float64, error) {
	if _, err := x.writeLocked([]byte(cmd)); err != nil {
		return 0, err
	}
	time.Sleep(settling)
	for _, check := range []struct{ query, want string }{{"FUNC1?", function}, {"RANGE?", expectedRange}, {"AUTO?", "0"}} {
		s, err := x.queryLocked(check.query)
		if err != nil {
			return 0, err
		}
		if strings.Trim(s, "\"") != check.want {
			return 0, fmt.Errorf("after %s: %s returned %q, want %q", cmd, check.query, s, check.want)
		}
	}
	return x.valueLocked()
}

// GetMeasureVA_DC reads sequentially with fixed 10 A DC and 50 V DC ranges.
// Only use with appropriate wiring. A successful call leaves the meter in DCV.
func (x *XDM1041) GetMeasureVA_DC() (Measure, error) {
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.measureVALocked(SWITH_RANGE_TIMEOUT)
}

// Deprecated: use GetMeasureVA_DC.
func (x *XDM1041) GetMeassureVA_DC() (Measure, error) { return x.GetMeasureVA_DC() }

// MeasureFastVA uses the settling interval tested on the 24 V XDM1041 V4.2.0
// bench. It requires a confirmed fast rate and the same wiring as GetMeasureVA_DC.
func (x *XDM1041) MeasureFastVA() (Measure, error) {
	x.mu.Lock()
	defer x.mu.Unlock()
	rate, err := x.queryLocked("RATE?")
	if err != nil {
		return Measure{}, err
	}
	if rate != "F" {
		return Measure{}, fmt.Errorf("fast DC pair requires RATE F, got %q", rate)
	}
	return x.measureVALocked(1800 * time.Millisecond)
}

func (x *XDM1041) measureVALocked(settling time.Duration) (Measure, error) {
	var m Measure
	i, err := x.measureOnRangeLocked("CONF:CURR:DC 10", "CURR", "10 A", settling)
	if err != nil {
		return m, err
	}
	m.CurrentDC = i
	m.VoltageDC, err = x.measureOnRangeLocked("CONF:VOLT:DC 50", "VOLT", "50 V", settling)
	return m, err
}

// MeasureACRMS reads sequential RMS values on the wired AC bench. The fast
// settling interval was checked separately on an XDM1041 V4.3.0.
func (x *XDM1041) MeasureACRMS() (volts, amps float64, err error) {
	x.mu.Lock()
	defer x.mu.Unlock()
	rate, err := x.queryLocked("RATE?")
	if err != nil {
		return 0, 0, err
	}
	if rate != "F" {
		return 0, 0, fmt.Errorf("AC RMS pair requires RATE F, got %q", rate)
	}
	const settling = 2200 * time.Millisecond
	amps, err = x.measureOnRangeLocked("CONF:CURR:AC 10", "CURR AC", "10 A", settling)
	if err != nil {
		return 0, 0, err
	}
	if amps < 0 || amps > 10 {
		return 0, amps, fmt.Errorf("AC current outside 10 A range: %g A", amps)
	}
	volts, err = x.measureOnRangeLocked("CONF:VOLT:AC 500", "VOLT AC", "500 V", settling)
	if err == nil && (volts <= 0 || volts >= 500) {
		err = fmt.Errorf("invalid voltage on AC 500 V range: %g V", volts)
	}
	return volts, amps, err
}
