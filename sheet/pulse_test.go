package sheet

import (
	"testing"
	"time"
)

func TestPulse(t *testing.T) {
	var p Pulse
	for i := 0; i < 3; i++ {
		p.Next(time.Unix(5400+int64(30*i), 0), true, 1, 2)
	}
	a := p.data()
	if a[0].Values[0][0] != "ERROR" || p.Errors != 3 || a[1].Range != "'MikaHeartbeat'!A5:F5" {
		t.Fatal(a)
	}
	p.Next(time.Unix(5490, 0), false, 0, 0)
	if p.Errors != 0 || p.Previous.Unix() != 5460 || p.data()[0].Values[0][0] != "OK" || a[0].Values[0][3] != 3 {
		t.Fatal(p)
	}
}
