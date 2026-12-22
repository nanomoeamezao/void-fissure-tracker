package desktop

import (
	"os"
	"strings"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"

	"voidfissures/internal/assets"
)

func TestExecutableIcon(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	var icon uintptr
	extract := windows.NewLazySystemDLL("shell32.dll").NewProc("ExtractIconExW")
	extract.Call(uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(exe))), 0, uintptr(unsafe.Pointer(&icon)), 0, 1)
	if icon == 0 {
		t.Fatal("Windows could not extract the application icon")
	}
	user32.NewProc("DestroyIcon").Call(icon)
}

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
