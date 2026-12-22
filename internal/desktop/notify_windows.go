package desktop

import (
	"context"
	"fmt"
	wr "github.com/wailsapp/wails/v2/pkg/runtime"
	"time"
	"voidfissures/internal/fissure"
)

func toastText(e fissure.Event, now time.Time) (string, string) {
	mode := map[fissure.Mode]string{fissure.Normal: "Normal", fissure.SteelPath: "Steel Path", fissure.VoidStorms: "Void Storm"}[e.Mode]
	remaining := "less than 1 min left"
	if n := int(e.End.Sub(now) / time.Minute); n > 0 {
		remaining = fmt.Sprintf("%d min left", n)
	}
	label := e.Node
	if e.Region != "" {
		label += " (" + e.Region + ")"
	}
	return mode + " · " + e.Tier, label + " · " + e.Mission + " · " + remaining
}
func send(ctx context.Context, e fissure.Event, valid func() bool) error {
	now := time.Now()
	if !now.Before(e.End) {
		return nil
	}
	title, body := toastText(e, now)
	if !valid() || !time.Now().Before(e.End) {
		return nil
	}
	return wr.SendNotification(ctx, wr.NotificationOptions{ID: e.ID, Title: title, Body: body})
}
