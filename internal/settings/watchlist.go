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

type file struct {
	Version      int             `json:"version"`
	ScalePercent json.RawMessage `json:"scalePercent"`
	Categories   fissure.Watch   `json:"categories"`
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
func Load(path string) (fissure.Watch, int, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		w := fissure.Defaults()
		return w, defaultScale, Save(path, w, defaultScale)
	}
	if err != nil {
		return nil, defaultScale, err
	}
	var f file
	if err = json.Unmarshal(data, &f); err != nil {
		return nil, defaultScale, err
	}
	if f.Version != 1 {
		return nil, defaultScale, fmt.Errorf("unsupported watchlist version %d", f.Version)
	}
	if err = Validate(f.Categories); err != nil {
		return nil, defaultScale, err
	}
	if f.ScalePercent == nil {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(data, &fields); err != nil {
			return f.Categories, defaultScale, err
		}
		fields["scalePercent"] = json.RawMessage(strconv.Itoa(defaultScale))
		return f.Categories, defaultScale, write(path, fields)
	}
	var scale int
	if json.Unmarshal(f.ScalePercent, &scale) != nil || scale < 75 || scale > 200 {
		scale = defaultScale
	}
	return f.Categories, scale, nil
}
func Save(path string, w fissure.Watch, scale int) error {
	if err := Validate(w); err != nil {
		return err
	}
	categories := w.Clone()
	for k, s := range categories {
		slices.Sort(s.Nodes)
		slices.Sort(s.Missions)
		s.Nodes = slices.Compact(s.Nodes)
		s.Missions = slices.Compact(s.Missions)
		categories[k] = s
	}
	return write(path, file{1, json.RawMessage(strconv.Itoa(scale)), categories})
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
	tmp, err := os.CreateTemp(dir, "watchlist-*.tmp")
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
