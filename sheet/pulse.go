package sheet

import (
	"context"
	"fmt"
	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
	"log"
	"time"
)

// Pulse contains no article, recipient, or credential data.
type Pulse struct {
	At, Previous            time.Time
	Errors, Sends, Archives int
}

func (p *Pulse) Next(now time.Time, failed bool, sends, archives int) {
	p.Previous, p.At = p.At, now
	p.Sends, p.Archives = sends, archives
	if failed {
		p.Errors++
	} else {
		p.Errors = 0
	}
}

func (p Pulse) data() []*sheets.ValueRange {
	stamp := func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		return t.In(time.FixedZone("KST", 9*3600)).Format(time.RFC3339)
	}
	status := "OK"
	if p.Errors > 0 {
		status = "ERROR"
	}
	values := [][]interface{}{{status, stamp(p.At), stamp(p.Previous), p.Errors, p.Sends, p.Archives}}
	slot := 3 + (p.At.Unix()/30)%180
	return []*sheets.ValueRange{
		{Range: "'MikaHeartbeat'!A2:F2", Values: values},
		{Range: fmt.Sprintf("'MikaHeartbeat'!A%d:F%d", slot, slot), Values: values},
	}
}

// Publish runs on a value copy, off the delivery path. Never create a tab
// or overwrite data in an unprovisioned spreadsheet.
func (p Pulse) Publish(id string) {
	if p.write(id) != nil {
		log.Print("상태 신호 기록 실패")
	}
}
func (p Pulse) write(id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	conf, err := credentialsConfig()
	if err != nil {
		return err
	}
	srv, err := sheets.NewService(ctx, option.WithHTTPClient(conf.Client(ctx)))
	if err != nil {
		return err
	}
	v := srv.Spreadsheets.Values
	header, err := v.Get(id, "'MikaHeartbeat'!A1").Context(ctx).Do()
	if err != nil {
		return err
	}
	if len(header.Values) != 1 || len(header.Values[0]) != 1 || header.Values[0][0] != "mika-v1" {
		return fmt.Errorf("unconfigured status tab")
	}
	_, err = v.BatchUpdate(id, &sheets.BatchUpdateValuesRequest{ValueInputOption: "RAW", Data: p.data()}).Context(ctx).Do()
	return err
}
