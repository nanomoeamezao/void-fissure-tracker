package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"voidfissures/internal/fissure"
)

const defaultScale = 100

type Preferences struct {
	ScalePercent         int
	AlwaysOnTop          bool
	NotificationsEnabled bool
	MinArbitrationRank   int
}

type file struct {
	Version              int             `json:"version"`
	ScalePercent         json.RawMessage `json:"scalePercent"`
	AlwaysOnTop          json.RawMessage `json:"alwaysOnTop"`
	NotificationsEnabled json.RawMessage `json:"notificationsEnabled"`
	MinArbitrationRank   json.RawMessage `json:"minArbitrationRank"`
	Categories           fissure.Watch   `json:"categories"`
}

func Validate(w fissure.Watch) error {
	if len(w) != 3 {
		return errors.New("expected three watch categories")
	}
	for _, m := range []fissure.Mode{fissure.Normal, fissure.SteelPath, fissure.VoidStorms} {
		s := w[m]
		if s.Missions == nil || s.Nodes == nil {
			return fmt.Errorf("incomplete watch category %s", m)
		}
	}
	return nil
}
func Load(path string) (fissure.Watch, Preferences, error) {
	prefs := Preferences{ScalePercent: defaultScale, NotificationsEnabled: true}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		w := fissure.Defaults()
		return w, prefs, Save(path, w, prefs)
	}
	if err != nil {
		return nil, prefs, err
	}
	var f file
	if err = json.Unmarshal(data, &f); err != nil {
		return nil, prefs, err
	}
	if f.Version != 1 {
		return nil, prefs, fmt.Errorf("unsupported config version %d", f.Version)
	}
	if err = Validate(f.Categories); err != nil {
		return nil, prefs, err
	}
	prefs.AlwaysOnTop = string(f.AlwaysOnTop) == "true"
	prefs.NotificationsEnabled = string(f.NotificationsEnabled) != "false"
	var rank string
	if json.Unmarshal(f.MinArbitrationRank, &rank) == nil {
		prefs.MinArbitrationRank = max(0, slices.Index(fissure.ArbitrationRanks[:], rank))
	}
	if f.ScalePercent == nil {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(data, &fields); err != nil {
			return f.Categories, prefs, err
		}
		fields["scalePercent"] = json.RawMessage(strconv.Itoa(defaultScale))
		return f.Categories, prefs, write(path, fields)
	}
	var scale int
	if json.Unmarshal(f.ScalePercent, &scale) == nil && scale >= 75 && scale <= 200 {
		prefs.ScalePercent = scale
	}
	return f.Categories, prefs, nil
}
func Save(path string, w fissure.Watch, prefs Preferences) error {
	if err := Validate(w); err != nil {
		return err
	}
	if prefs.MinArbitrationRank < 0 || prefs.MinArbitrationRank >= len(fissure.ArbitrationRanks) {
		return errors.New("invalid minimum Arbitration rank")
	}
	categories := w.Clone()
	for k, s := range categories {
		slices.Sort(s.Nodes)
		slices.Sort(s.Missions)
		s.Nodes = slices.Compact(s.Nodes)
		s.Missions = slices.Compact(s.Missions)
		categories[k] = s
	}
	return write(path, file{
		Version:              1,
		ScalePercent:         json.RawMessage(strconv.Itoa(prefs.ScalePercent)),
		AlwaysOnTop:          json.RawMessage(strconv.FormatBool(prefs.AlwaysOnTop)),
		NotificationsEnabled: json.RawMessage(strconv.FormatBool(prefs.NotificationsEnabled)),
		MinArbitrationRank:   json.RawMessage(strconv.Quote(fissure.ArbitrationRanks[prefs.MinArbitrationRank])),
		Categories:           categories,
	})
}

func write(path string, value any) error {
	body, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "config-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err = tmp.Write(append(body, '\n')); err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	from, err := windows.UTF16PtrFromString(tmp.Name())
	if err != nil {
		return err
	}
	to, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	return windows.MoveFileEx(from, to, windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH)
}
