package main

import (
	"golang.org/x/sys/windows"
	"os"
	"slices"
	"voidfissures/internal/desktop"
)

func main() {
	if err := desktop.Run(slices.Contains(os.Args[1:], "--startup")); err != nil {
		windows.MessageBox(0, windows.StringToUTF16Ptr(err.Error()), windows.StringToUTF16Ptr("Void Fissures"), windows.MB_OK|windows.MB_ICONERROR)
		os.Exit(1)
	}
}
