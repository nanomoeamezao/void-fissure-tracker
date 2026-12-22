package desktop

import (
	"encoding/xml"
	"testing"
	"time"
	"voidfissures/internal/fissure"
)

func TestNotificationXML(t *testing.T) {
	now := time.Unix(100, 0)
	e := fissure.Event{Mode: fissure.VoidStorms, Tier: "Axi", Node: "<Lu-Yan> & Fenton's", Region: "Veil", Mission: "Survival", End: now.Add(59 * time.Minute)}
	var result struct {
		Text []string `xml:"visual>binding>text"`
	}
	b := notificationXML(e, now)
	if err := xml.Unmarshal([]byte(b), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Text) != 2 || result.Text[0] != "Void Storm · Axi" || result.Text[1] != "<Lu-Yan> & Fenton's (Veil) · Survival · 59 min left" {
		t.Fatal(result)
	}
}
func TestToastCancelled(t *testing.T) {
	for _, item := range []struct {
		end   time.Time
		valid bool
	}{{time.Now().Add(time.Hour), false}, {time.Now().Add(-1 * time.Second), true}} {
		calls := 0
		err := deliver(fissure.Event{End: item.end}, func() bool { return item.valid }, func(string, string) error { calls++; return nil })
		if err != nil || calls != 0 {
			t.Fatal("delivered expired/cancelled notification")
		}
	}
}
