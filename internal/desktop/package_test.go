package desktop

import (
	"strings"
	"testing"
	"voidfissures/internal/assets"
)

func TestNativeBundle(t *testing.T) {
	for path := range assets.Files {
		if !strings.HasPrefix(path, "data/") {
			t.Errorf("unneeded web asset %s", path)
		}
	}
	if assets.Files["data/LICENSE"] == "" || assets.Files["data/source.json"] == "" {
		t.Fatal("missing catalog notice")
	}
}
