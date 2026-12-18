package xdm1041

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Mock SerialDevice implementation for testing
type mockSerialDevice struct {
	writeCalls [][]byte
	readBuf    []byte
	WriteFunc  func([]byte) (int, error)
	replies    []string
	chunk      int
}

func (m *mockSerialDevice) Write(data []byte) (int, error) {
	m.writeCalls = append(m.writeCalls, data)
	if m.WriteFunc != nil {
		return m.WriteFunc(data)
	}
	if len(m.replies) > 0 && strings.HasSuffix(string(data), "?\n") {
		m.readBuf = []byte(m.replies[0])
		m.replies = m.replies[1:]
	}
	return len(data), nil // Simulate success
}

func (m *mockSerialDevice) ReadMessage() ([]byte, error) {
	return m.readBuf, nil
}

func (m *mockSerialDevice) Read(b []byte) (int, error) {
	if m.chunk > 0 && len(b) > m.chunk {
		b = b[:m.chunk]
	}
	n := copy(b, m.readBuf)
	m.readBuf = m.readBuf[n:]
	return n, nil
}

func (m *mockSerialDevice) Close() error { return nil }

// TestNewXDM1041 checks initialization sets rate and identity correctly
func TestNewXDM1041(t *testing.T) {
	mock := &mockSerialDevice{readBuf: []byte("OWON,XDM1041,MockIdentity\r\n"), chunk: 3}
	xdm, err := NewXDM1041(mock)
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, "M", xdm.MeasuresSpeed)
	assert.Equal(t, "OWON,XDM1041,MockIdentity", xdm.Identity)
	assert.Equal(t, "*IDN?\n", string(mock.writeCalls[0]))
}

// TestWrite ensures newline is added and writes correctly
func TestWrite(t *testing.T) {
	mock := &mockSerialDevice{}
	xdm := XDM1041{Device: mock}
	backing := []byte("TEST!")
	n, err := xdm.Write(backing[:4])
	assert.Equal(t, "TEST!", string(backing))
	assert.Equal(t, 5, n)
	assert.NoError(t, err)
	assert.Equal(t, []byte("TEST\n"), mock.writeCalls[0])
}

// TestGetIdentity sends *IDN? and reads response
func TestGetIdentity(t *testing.T) {
	mock := &mockSerialDevice{readBuf: []byte("12345\r\n")}
	xdm := XDM1041{Device: mock}
	id := xdm.GetIdentity()
	assert.Equal(t, "12345", id)
	assert.Equal(t, "*IDN?\n", string(mock.writeCalls[0]))
}

// TestSetRate sets valid rates and errors on invalid
func TestSetRate(t *testing.T) {
	mock := &mockSerialDevice{}
	xdm := XDM1041{Device: mock}
	err := xdm.setRate("S")
	assert.NoError(t, err)
	assert.Equal(t, "RATE S\n", string(mock.writeCalls[0]))

	err = xdm.SetRateSlow()
	assert.NoError(t, err)

	err = xdm.setRate("X") // Invalid rate
	assert.Error(t, err)
}

// TestControlMode sets remote/local modes correctly
func TestSetRemoteControll(t *testing.T) {
	mock := &mockSerialDevice{}
	xdm := XDM1041{Device: mock}
	err := xdm.SetRemoteControll()
	assert.NoError(t, err)
	assert.Equal(t, "REM", xdm.ControlMode)
	assert.Equal(t, "SYST:REM\n", string(mock.writeCalls[0]))

	err = xdm.SetLocalControll()
	assert.NoError(t, err)
	assert.Equal(t, "LOC", xdm.ControlMode)
}

// TestMeasurementRangeVoltDC writes correct commands
func TestSetRangeVoltDc5(t *testing.T) {
	mock := &mockSerialDevice{}
	xdm := XDM1041{Device: mock}
	err := xdm.SetRangeVoltDc5()
	assert.NoError(t, err)
	assert.Equal(t, "CONF:VOLT:DC 5\n", string(mock.writeCalls[0]))
}

// TestGetValue parses valid float and errors on invalid
func TestGetValue(t *testing.T) {
	mock := &mockSerialDevice{readBuf: []byte("123.45\n")}
	xdm := XDM1041{Device: mock}
	val, err := xdm.GetValue()
	assert.NoError(t, err)
	assert.Equal(t, 123.45, val)

	mock.readBuf = []byte("invalid\n")
	_, err = xdm.GetValue()
	assert.Error(t, err)
}

// TestGetMeassureVA_DC combines current and voltage reads
func TestGetMeassureVA_DC(t *testing.T) {
	mock := &mockSerialDevice{replies: []string{"\"CURR\"\n", "10 A\n", "0\n", "0.253\n", "\"VOLT\"\n", "50 V\n", "0\n", "24.0\n"}}
	xdm := XDM1041{Device: mock}

	meas, err := xdm.GetMeassureVA_DC()
	assert.NoError(t, err)
	assert.Equal(t, 0.253, meas.CurrentDC)
	assert.Equal(t, 24.0, meas.VoltageDC)
	assert.Equal(t, 0.253*24.0, meas.Power())
	assert.Equal(t, "CONF:CURR:DC 10\nFUNC1?\nRANGE?\nAUTO?\nMEAS?\nCONF:VOLT:DC 50\nFUNC1?\nRANGE?\nAUTO?\nMEAS?\n", string(bytes.Join(mock.writeCalls, nil)))
}

// TestErrorHandlingOnRead checks error propagation
func TestGetValueWithError(t *testing.T) {
	mock := &mockSerialDevice{
		readBuf: []byte(""),
	}
	xdm := XDM1041{Device: mock}
	_, err := xdm.GetValue()
	assert.Error(t, err)
}

// TestWriteErrorPropagates ensures errors from Write are returned
func TestSetRangeVoltDcWithError(t *testing.T) {
	mock := &mockSerialDevice{
		WriteFunc: func([]byte) (int, error) { return 0, errors.New("write failed") },
	}
	xdm := XDM1041{Device: mock}
	err := xdm.SetRangeVoltDc5()
	assert.Error(t, err)
}

// TestBoundaryValues for resistor ranges
func TestSetResistorRanges(t *testing.T) {
	mock := &mockSerialDevice{}
	xdm := XDM1041{Device: mock}
	err := xdm.SetRangeResAuto() // Should write RES_AUTO command
	assert.NoError(t, err)
	assert.Equal(t, "CONF:RES AUTO\n", string(mock.writeCalls[0]))
}

// TestCapacitorRanges writes correct commands for capacitor settings
func TestSetCapAuto(t *testing.T) {
	mock := &mockSerialDevice{}
	xdm := XDM1041{Device: mock}
	err := xdm.SetRangeCapAuto()
	assert.NoError(t, err)
	assert.Equal(t, "CONF:CAP AUTO\n", string(mock.writeCalls[0]))
}

func TestMeasurePower(t *testing.T) {
	for _, tc := range []struct{ v, a, w float64 }{{5, 2, 10}, {0, 2, 0}, {5, 0, 0}, {0, 0, 0}, {5, -1, -5}} {
		m := Measure{VoltageDC: tc.v, CurrentDC: tc.a}
		assert.Equal(t, tc.w, m.Power())
	}
}

func TestSCPICommands(t *testing.T) {
	for _, tc := range []struct {
		cmd  []byte
		want string
	}{
		{IDETITY, "*IDN?"}, {RATE, "RATE?"}, {RANGE, "RANGE?"}, {MEASS, "MEAS?"},
		{VOLT_DC, "CONF:VOLT:DC AUTO"}, {VOLT_DC_50e, "CONF:VOLT:DC 50E-3"},
		{VOLT_DC_500e, "CONF:VOLT:DC 500E-3"}, {VOLT_DC_5, "CONF:VOLT:DC 5"},
		{VOLT_DC_50, "CONF:VOLT:DC 50"}, {VOLT_DC_500, "CONF:VOLT:DC 500"},
		{VOLT_DC_1000, "CONF:VOLT:DC 1000"}, {VOLT_AC, "CONF:VOLT:AC AUTO"},
		{CURR_DC_500u, "CONF:CURR:DC 500E-6"}, {CURR_DC_5m, "CONF:CURR:DC 5E-3"},
		{CURR_DC_5, "CONF:CURR:DC 5"}, {CURR_DC_10, "CONF:CURR:DC 10"},
		{CURR_AC, "CONF:CURR:AC AUTO"}, {RES_AUTO, "CONF:RES AUTO"},
		{RES_500, "CONF:RES 500"}, {RES_5k, "CONF:RES 5E3"}, {RES_50k, "CONF:RES 50E3"},
		{CAP_AUTO, "CONF:CAP AUTO"}, {CAP_50nF, "CONF:CAP 50E-9"},
		{CAP_500nF, "CONF:CAP 500E-9"}, {CAP_5uF, "CONF:CAP 5E-6"},
	} {
		assert.Equal(t, tc.want, string(tc.cmd))
	}
}

func TestMeasureACRMS(t *testing.T) {
	m := &mockSerialDevice{replies: []string{"F\n", "\"CURR AC\"\n", "10 A\n", "0\n", "0.25\n", "\"VOLT AC\"\n", "500 V\n", "0\n", "230.5\n"}}
	x := XDM1041{Device: m}
	v, a, err := x.MeasureACRMS()
	assert.NoError(t, err)
	assert.Equal(t, 230.5, v)
	assert.Equal(t, 0.25, a)
	assert.Equal(t, "RATE?\nCONF:CURR:AC 10\nFUNC1?\nRANGE?\nAUTO?\nMEAS?\nCONF:VOLT:AC 500\nFUNC1?\nRANGE?\nAUTO?\nMEAS?\n", string(bytes.Join(m.writeCalls, nil)))
}

func TestIncompleteReplyStopsSession(t *testing.T) {
	m := &mockSerialDevice{readBuf: []byte("2.39")}
	x := XDM1041{Device: m}
	_, err := x.GetValue()
	assert.ErrorIs(t, err, os.ErrDeadlineExceeded)
	m.readBuf = []byte("8E+01\r\n")
	_, err = x.GetValue()
	assert.ErrorIs(t, err, os.ErrDeadlineExceeded)
	assert.Len(t, m.writeCalls, 1)
}

func TestShortWrite(t *testing.T) {
	m := &mockSerialDevice{WriteFunc: func([]byte) (int, error) { return 1, nil }}
	x := XDM1041{Device: m}
	_, err := x.GetValue()
	assert.ErrorIs(t, err, io.ErrShortWrite)
}

func TestWrongCurrentRangeStopsPair(t *testing.T) {
	m := &mockSerialDevice{replies: []string{"\"CURR\"\n", "500 mA\n"}}
	x := XDM1041{Device: m}
	_, err := x.GetMeassureVA_DC()
	assert.Error(t, err)
	assert.Len(t, m.writeCalls, 3)
}

func TestFastPairRefusesMediumRateBeforeRangeSwitch(t *testing.T) {
	m := &mockSerialDevice{replies: []string{"M\r\n"}}
	x := XDM1041{Device: m}
	_, err := x.MeasureFastVA()
	assert.Error(t, err)
	assert.Equal(t, [][]byte{[]byte("RATE?\n")}, m.writeCalls)
}

func TestConcurrentReadings(t *testing.T) {
	m := &mockSerialDevice{chunk: 1}
	x := XDM1041{Device: m}
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		m.replies = append(m.replies, "0.254\r\n")
	}
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); v, err := x.GetValue(); assert.NoError(t, err); assert.Equal(t, 0.254, v) }()
	}
	wg.Wait()
}
