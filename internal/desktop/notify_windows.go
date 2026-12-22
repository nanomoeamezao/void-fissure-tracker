package desktop

import (
	"fmt"
	"html"
	"time"

	"git.sr.ht/~jackmordaunt/go-toast/v2/wintoast"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"voidfissures/internal/fissure"
)

const appID = "VoidFissures.exe"

func setupNotifications() error {
	guid := "{270005CF-2E76-4201-975F-433481068DB4}"
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Classes\AppUserModelId\`+appID, registry.QUERY_VALUE)
	if err == nil {
		defer k.Close()
		if existing, _, err := k.GetStringValue("CustomActivator"); err == nil {
			if _, err = windows.GUIDFromString(existing); err == nil {
				guid = existing
			}
		}
	}
	wintoast.SetActivationCallback(func(string, string, []wintoast.UserData) { showRunning() })
	return wintoast.SetAppData(wintoast.AppData{AppID: appID, GUID: guid})
}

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
func notificationXML(e fissure.Event, now time.Time) string {
	title, body := toastText(e, now)
	return `<toast><visual><binding template="ToastGeneric"><text>` + html.EscapeString(title) + `</text><text>` + html.EscapeString(body) + `</text></binding></visual></toast>`
}

func deliver(e fissure.Event, valid func() bool, push func(string, string) error) error {
	body := notificationXML(e, time.Now())
	if !valid() || !time.Now().Before(e.End) {
		return nil
	}
	return push(appID, body)
}

func send(e fissure.Event, valid func() bool) error {
	return deliver(e, valid, func(id, body string) error { return wintoast.Push(id, body) })
}
