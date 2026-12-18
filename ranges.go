package xdm1041

import "time"

var (
	// service command
	IDETITY = []byte("*IDN?")
	RATE    = []byte("RATE?")  // speed rate
	RANGE   = []byte("RANGE?") // Measurement range
	MEASS   = []byte("MEAS?")  // Read measurement
	// Config command
	// volt DC
	VOLT         = []byte("CONF:VOLT")
	VOLT_DC      = []byte("CONF:VOLT:DC AUTO")   // auto range
	VOLT_DC_50e  = []byte("CONF:VOLT:DC 50E-3")  // 50 mV
	VOLT_DC_500e = []byte("CONF:VOLT:DC 500E-3") // 500 mV
	VOLT_DC_5    = []byte("CONF:VOLT:DC 5")      // 5 V
	VOLT_DC_50   = []byte("CONF:VOLT:DC 50")     // 50 V
	VOLT_DC_500  = []byte("CONF:VOLT:DC 500")    // 500 V
	VOLT_DC_1000 = []byte("CONF:VOLT:DC 1000")   // 1000 V
	// volt AC
	VOLT_AC      = []byte("CONF:VOLT:AC AUTO")   // auto range
	VOLT_AC_500e = []byte("CONF:VOLT:AC 500E-3") // 500 AC mV
	VOLT_AC_5    = []byte("CONF:VOLT:AC 5")      // 5 AC V
	VOLT_AC_50   = []byte("CONF:VOLT:AC 50")     // 50 AC V
	VOLT_AC_500  = []byte("CONF:VOLT:AC 500")    // 500 AC V
	VOLT_AC_750  = []byte("CONF:VOLT:AC 750")    // 750 AC V
	// current DC
	CURR         = []byte("CONF:CURR")           // default DC 5 A (10 A connector)
	CURR_DC_500u = []byte("CONF:CURR:DC 500E-6") // 500 uA (600 mA connector)
	CURR_DC_5m   = []byte("CONF:CURR:DC 5E-3")   // 5 mA (600 mA connector)
	CURR_DC_50m  = []byte("CONF:CURR:DC 50E-3")  // 50 mA (600 mA connector)
	CURR_DC_500m = []byte("CONF:CURR:DC 500E-3") // 500 mA (600 mA connector)
	CURR_DC_5    = []byte("CONF:CURR:DC 5")      // 5 A (10 A connector)
	CURR_DC_10   = []byte("CONF:CURR:DC 10")     // 10 A (10 A connector)
	// current AC
	CURR_AC      = []byte("CONF:CURR:AC AUTO")   // current AC auto range
	CURR_AC_500u = []byte("CONF:CURR:AC 500E-6") // 500 uA (600 mA connector)
	CURR_AC_5m   = []byte("CONF:CURR:AC 5E-3")   // 5 mA (600 mA connector)
	CURR_AC_50m  = []byte("CONF:CURR:AC 50E-3")  // 50 mA (600 mA connector)
	CURR_AC_500m = []byte("CONF:CURR:AC 500E-3") // 500 mA (600 mA connector)
	CURR_AC_5    = []byte("CONF:CURR:AC 5")      // 5 A (10 A connector)
	CURR_AC_10   = []byte("CONF:CURR:AC 10")     // 10 A (10 A connector)
	// Resistance
	RES_AUTO = []byte("CONF:RES AUTO")
	RES_500  = []byte("CONF:RES 500")   // 500 Ω range
	RES_5k   = []byte("CONF:RES 5E3")   // 5 KΩ range
	RES_50k  = []byte("CONF:RES 50E3")  // 50 KΩ range
	RES_500k = []byte("CONF:RES 500E3") // 500 KΩ range
	RES_5M   = []byte("CONF:RES 5E6")   // 5 MΩ range
	RES_50M  = []byte("CONF:RES 50E6")  // 50 MΩ range
	// Capacitance
	CAP_AUTO  = []byte("CONF:CAP AUTO")   // Auto range
	CAP_50nF  = []byte("CONF:CAP 50E-9")  // 50 nF range
	CAP_500nF = []byte("CONF:CAP 500E-9") // 500 nF range
	CAP_5uF   = []byte("CONF:CAP 5E-6")   // 5 uF range
	CAP_50uF  = []byte("CONF:CAP 50E-6")  // 50 uF range
	CAP_500uF = []byte("CONF:CAP 500E-6") // 500 uF range
	CAP_5mF   = []byte("CONF:CAP 5E-3")   // 5 mF range
	CAP_50mF  = []byte("CONF:CAP 50E-3")  // 50 mF range
	// Service timeouts
	// Legacy compatibility only. Set the read timeout on the transport.
	COMMUNICATION_TIMEOUT = time.Millisecond * 350
	COMUNICATION_TIMEOUT  = COMMUNICATION_TIMEOUT
	SWITH_RANGE_TIMEOUT   = 3 * time.Second
)

func (x *XDM1041) SetRangeVolt() error {
	return x.setRange(VOLT)
}

func (x *XDM1041) SetRangeVoltDc() error {
	return x.setRange(VOLT_DC)
}

func (x *XDM1041) SetRangeVoltDc50e() error {
	return x.setRange(VOLT_DC_50e)
}

func (x *XDM1041) SetRangeVoltDc500e() error {
	return x.setRange(VOLT_DC_500e)
}

func (x *XDM1041) SetRangeVoltDc5() error {
	return x.setRange(VOLT_DC_5)
}

func (x *XDM1041) SetRangeVoltDc50() error {
	return x.setRange(VOLT_DC_50)
}

func (x *XDM1041) SetRangeVoltDc500() error {
	return x.setRange(VOLT_DC_500)
}

func (x *XDM1041) SetRangeVoltAc() error {
	return x.setRange(VOLT_AC)
}

func (x *XDM1041) SetRangeAc() error {
	return x.setRange(VOLT_AC)
}

func (x *XDM1041) SetRangeVoltAc500e() error {
	return x.setRange(VOLT_AC_500e)
}

func (x *XDM1041) SetRangeVoltAc5() error {
	return x.setRange(VOLT_AC_5)
}

func (x *XDM1041) SetRangeVoltAc50() error {
	return x.setRange(VOLT_AC_50)
}

func (x *XDM1041) SetRangeVoltAc500() error {
	return x.setRange(VOLT_AC_500)
}

func (x *XDM1041) SetRangeVoltAc750() error {
	return x.setRange(VOLT_AC_750)
}

func (x *XDM1041) SetRangeCurrentDc() error {
	return x.setRange(CURR_DC_5)
}

func (x *XDM1041) SetRangeCurr() error {
	return x.setRange(CURR)
}

func (x *XDM1041) SetRangeCurrDc() error {
	return x.setRange(CURR_DC_5)
}

func (x *XDM1041) SetRangeCurrDc500u() error {
	return x.setRange(CURR_DC_500u)
}

func (x *XDM1041) SetRangeCurrDc5m() error {
	return x.setRange(CURR_DC_5m)
}

func (x *XDM1041) SetRangeCurrDc50m() error {
	return x.setRange(CURR_DC_50m)
}

func (x *XDM1041) SetRangeCurrDc500m() error {
	return x.setRange(CURR_DC_500m)
}

func (x *XDM1041) SetRangeCurrDc5() error {
	return x.setRange(CURR_DC_5)
}

func (x *XDM1041) SetRangeCurrDc10() error {
	return x.setRange(CURR_DC_10)
}

func (x *XDM1041) SetRangeResistor() error {
	return x.setRange(RES_500)
}

func (x *XDM1041) SetRangeResAuto() error {
	return x.setRange(RES_AUTO)
}

func (x *XDM1041) SetRangeRes500() error {
	return x.setRange(RES_500)
}

func (x *XDM1041) SetRangeRes5k() error {
	return x.setRange(RES_5k)
}

func (x *XDM1041) SetRangeRes50k() error {
	return x.setRange(RES_50k)
}

func (x *XDM1041) SetRangeRes500k() error {
	return x.setRange(RES_500k)
}

func (x *XDM1041) SetRangeRes5M() error {
	return x.setRange(RES_5M)
}

func (x *XDM1041) SetRangeRes50M() error {
	return x.setRange(RES_50M)
}

func (x *XDM1041) SetRangeCapAuto() error {
	return x.setRange(CAP_AUTO)
}

func (x *XDM1041) SetRangeCap50nf() error {
	return x.setRange(CAP_50nF)
}

func (x *XDM1041) SetRangeCap500nf() error {
	return x.setRange(CAP_500nF)
}

func (x *XDM1041) SetRangeCap5uf() error {
	return x.setRange(CAP_5uF)
}

func (x *XDM1041) SetRangeCap50uf() error {
	return x.setRange(CAP_50uF)
}

func (x *XDM1041) SetRangeCap500uf() error {
	return x.setRange(CAP_500uF)
}

func (x *XDM1041) SetRangeCap5mf() error {
	return x.setRange(CAP_5mF)
}

func (x *XDM1041) SetRangeCap50mf() error {
	return x.setRange(CAP_50mF)
}
