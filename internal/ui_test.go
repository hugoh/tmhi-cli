package internal

import (
	"bytes"
	"os"
	"strings"
	"testing"

	tmhi "github.com/hugoh/tmhi-gateway/v3"
	"github.com/pterm/pterm"
	"github.com/stretchr/testify/assert"
)

const (
	testAPN      = "test.apn"
	testRegState = "registered"
)

// captureDefaultOutput disables pterm styling and redirects its default
// output to a buffer for the duration of the test, returning that buffer.
func captureDefaultOutput(t *testing.T) *bytes.Buffer {
	t.Helper()

	pterm.DisableStyling()
	t.Cleanup(pterm.EnableStyling)

	var buf bytes.Buffer

	pterm.SetDefaultOutput(&buf)
	t.Cleanup(func() { pterm.SetDefaultOutput(os.Stdout) })

	return &buf
}

func TestDisplayStatusResult(t *testing.T) {
	const upMessage = "Web interface up"

	t.Run("web interface up", func(t *testing.T) {
		buf := captureDefaultOutput(t)

		displayStatusResult(&tmhi.StatusResult{WebInterfaceUp: true, Registration: testRegState})

		assert.Contains(t, buf.String(), upMessage)
		assert.Contains(t, buf.String(), "Registration status: "+testRegState)
	})

	t.Run("web interface down", func(t *testing.T) {
		buf := captureDefaultOutput(t)

		displayStatusResult(&tmhi.StatusResult{StatusCode: 503})

		assert.NotContains(t, buf.String(), upMessage)
	})
}

func TestDisplaySignalResult(t *testing.T) {
	pterm.DisableStyling()
	t.Cleanup(pterm.EnableStyling)

	t.Run("with 4G signal", func(t *testing.T) {
		result := &tmhi.SignalResult{
			FourG: &tmhi.FourGSignal{
				ENBID: 12345,
				Bars:  4,
				Bands: []string{"B12"},
				RSRP:  -100,
				RSRQ:  -10,
				RSSI:  -70,
				SINR:  10,
				CID:   1001,
			},
			Generic: tmhi.GenericSignalInfo{
				APN:          "test.apn",
				HasIPv6:      true,
				Registration: "registered",
				Roaming:      false,
			},
		}

		assert.NotPanics(t, func() { displaySignalResult(result) })
	})

	t.Run("with 5G signal and antenna", func(t *testing.T) {
		result := &tmhi.SignalResult{
			FiveG: &tmhi.FiveGSignal{
				GNBID:       67890,
				AntennaUsed: "external",
				Bars:        5,
				Bands:       []string{"n41"},
				RSRP:        -90,
				RSRQ:        -8,
				RSSI:        -60,
				SINR:        15,
				CID:         2001,
			},
			Generic: tmhi.GenericSignalInfo{
				APN:          testAPN,
				HasIPv6:      true,
				Registration: testRegState,
				Roaming:      false,
			},
		}

		assert.NotPanics(t, func() { displaySignalResult(result) })
	})

	t.Run("with both 4G and 5G", func(t *testing.T) {
		result := &tmhi.SignalResult{
			FourG: &tmhi.FourGSignal{
				ENBID: 12345,
				Bars:  3,
				Bands: []string{"B4"},
				RSRP:  -105,
				RSRQ:  -12,
				RSSI:  -75,
				SINR:  8,
				CID:   1001,
			},
			FiveG: &tmhi.FiveGSignal{
				GNBID:       67890,
				AntennaUsed: "",
				Bars:        4,
				Bands:       []string{"n71"},
				RSRP:        -95,
				RSRQ:        -9,
				RSSI:        -65,
				SINR:        12,
				CID:         2001,
			},
			Generic: tmhi.GenericSignalInfo{
				APN:          "test.apn",
				HasIPv6:      true,
				Registration: "registered",
				Roaming:      false,
			},
		}

		assert.NotPanics(t, func() { displaySignalResult(result) })
	})
}

func TestDisplaySignalResult_EmptyResultWarns(t *testing.T) {
	buf := captureDefaultOutput(t)

	displaySignalResult(&tmhi.SignalResult{})

	assert.Contains(t, buf.String(), "No signal information available")
}

func TestDisplayInfoResult(t *testing.T) {
	pterm.DisableStyling()
	t.Cleanup(pterm.EnableStyling)

	result := &tmhi.InfoResult{}

	assert.NotPanics(t, func() { displayInfoResult(result) })
}

func TestDisplaySignalMetrics_Output(t *testing.T) {
	buf := captureDefaultOutput(t)

	displaySignalMetrics("Test Signal", &tmhi.SignalData{
		Bars:  3,
		Bands: []string{"n41"},
		RSRP:  -100,
		RSRQ:  -10,
		RSSI:  -70,
		SINR:  10,
		CID:   42,
	})

	for _, want := range []string{"RSRP", "RSRQ", "RSSI", "SINR", "-100", "42"} {
		assert.Contains(t, buf.String(), want)
	}
}

func TestDisplaySignalMetrics_MissingPowerIsNotRated(t *testing.T) {
	buf := captureDefaultOutput(t)

	displaySignalMetrics("Test Signal", &tmhi.SignalData{RSRP: 0, RSRQ: -12, RSSI: 0, SINR: 0})

	assert.Equal(t, 2, strings.Count(buf.String(), "n/a"), "RSRP and RSSI are never 0 dBm")
	assert.NotContains(t, buf.String(), "Excellent")
	assert.Contains(t, buf.String(), "0 dB ", "0 dB is a valid SINR")
}
