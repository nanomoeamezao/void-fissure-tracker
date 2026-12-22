package desktop

import (
	"golang.org/x/sys/windows"
	"unsafe"
	"voidfissures/internal/tracker"
)

var (
	kernel        = windows.NewLazySystemDLL("api-ms-win-core-realtime-l1-1-0.dll")
	interruptTime = kernel.NewProc("QueryInterruptTime")
	awakeTime     = kernel.NewProc("QueryUnbiasedInterruptTime")
)

func sleepCounter() (uint64, bool) {
	if interruptTime.Find() != nil || awakeTime.Find() != nil {
		return 0, false
	}
	for range 4 {
		var before, awake, after uint64
		interruptTime.Call(uintptr(unsafe.Pointer(&before)))
		ok, _, _ := awakeTime.Call(uintptr(unsafe.Pointer(&awake)))
		interruptTime.Call(uintptr(unsafe.Pointer(&after)))
		if ok != 0 && before == after && before >= awake {
			return before - awake, true
		}
	}
	return 0, false
}

func powerSignal(msg uint32, wParam uintptr) (tracker.Signal, bool) {
	const (
		wmPowerBroadcast = 0x218
		wmSessionChange  = 0x2b1
		wtsUnlock        = 8
	)
	if msg == wmSessionChange && wParam == wtsUnlock {
		return tracker.Unlock, true
	}
	if msg == wmPowerBroadcast {
		switch wParam {
		case 4:
			return tracker.Suspend, true
		case 18:
			return tracker.AutomaticResume, true
		case 7:
			return tracker.InteractiveResume, true
		}
	}
	return 0, false
}
