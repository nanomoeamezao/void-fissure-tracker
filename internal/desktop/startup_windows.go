package desktop

import (
	"errors"
	"fmt"
	"golang.org/x/sys/windows/registry"
	"path/filepath"
	"strings"
)

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`
const startupName = "VoidFissures"

func startupCommand(exe string) (string, error) {
	if !filepath.IsAbs(exe) || strings.ContainsAny(exe, "\x00\"") {
		return "", errors.New("invalid program path")
	}
	return fmt.Sprintf(`"%s" --startup`, exe), nil
}
func startsAtLogin(exe string) bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	v, _, err := k.GetStringValue(startupName)
	cmd, _ := startupCommand(exe)
	return err == nil && strings.EqualFold(v, cmd)
}
func setStartup(exe string, enabled bool) error {
	cmd, err := startupCommand(exe)
	if err != nil {
		return err
	}
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if enabled {
		return k.SetStringValue(startupName, cmd)
	}
	err = k.DeleteValue(startupName)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	return err
}
