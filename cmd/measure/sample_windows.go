package main

import (
	"errors"
	"golang.org/x/sys/windows"
	"time"
	"unsafe"
)

type Sample struct {
	PID, Parent             uint32
	Name                    string
	Born, PrivateWS, Commit uint64
	CPU                     time.Duration
	Issue                   string `json:",omitempty"`
}
type Totals struct {
	PrivateMiB, CommitMiB, CPUPercent float64
	Count                             int
	Partial                           bool
	CPUIncomplete                     bool
}

func total(prev, cur []Sample, dt time.Duration, cpus int) Totals {
	var out Totals
	out.CPUIncomplete = len(prev) != len(cur) || dt <= 0
	for _, p := range cur {
		out.Count++
		if p.Issue != "" {
			out.Partial = true
			out.CPUIncomplete = true
			continue
		}
		out.PrivateMiB += float64(p.PrivateWS) / (1 << 20)
		out.CommitMiB += float64(p.Commit) / (1 << 20)
		matched := false
		for _, old := range prev {
			if old.PID == p.PID && old.Born == p.Born && old.Issue == "" && p.CPU >= old.CPU && dt > 0 {
				matched = true
				out.CPUPercent += 100 * float64(p.CPU-old.CPU) / float64(dt) / float64(cpus)
				break
			}
		}
		if !matched {
			out.CPUIncomplete = true
		}
	}
	return out
}
func processes() ([]Sample, error) {
	h, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(h)
	var p windows.ProcessEntry32
	p.Size = uint32(unsafe.Sizeof(p))
	var all []Sample
	for err = windows.Process32First(h, &p); err == nil; err = windows.Process32Next(h, &p) {
		all = append(all, Sample{PID: p.ProcessID, Parent: p.ParentProcessID, Name: windows.UTF16ToString(p.ExeFile[:])})
	}
	if !errors.Is(err, windows.ERROR_NO_MORE_FILES) {
		return nil, err
	}
	return all, nil
}
func tree(root uint32, procs []Sample) []Sample {
	children := map[uint32][]Sample{}
	var branch []Sample
	for _, p := range procs {
		children[p.Parent] = append(children[p.Parent], p)
		if p.PID == root {
			branch = append(branch, p)
		}
	}
	seen := map[uint32]bool{root: true}
	for i := 0; i < len(branch); i++ {
		for _, p := range children[branch[i].PID] {
			if !seen[p.PID] {
				seen[p.PID] = true
				branch = append(branch, p)
			}
		}
	}
	return branch
}

var getMemory = windows.NewLazySystemDLL("kernel32.dll").NewProc("K32GetProcessMemoryInfo")

type memoryEx2 struct {
	size, faults            uint32
	values                  [8]uintptr
	privateUsage, privateWS uintptr
	sharedCommit            uint64
}

func number(ft windows.Filetime) uint64 {
	return (uint64(ft.HighDateTime) << 32) | uint64(ft.LowDateTime)
}
func (p *Sample) read() error {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, p.PID)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)
	var born, exit, kernel, user windows.Filetime
	if err = windows.GetProcessTimes(h, &born, &exit, &kernel, &user); err != nil {
		return err
	}
	p.Born = number(born)
	p.CPU = time.Duration(number(kernel)+number(user)) * 100
	var m memoryEx2
	m.size = uint32(unsafe.Sizeof(m))
	ok, _, err := getMemory.Call(uintptr(h), uintptr(unsafe.Pointer(&m)), uintptr(m.size))
	if ok == 0 {
		return err
	}
	p.PrivateWS = uint64(m.privateWS)
	p.Commit = uint64(m.privateUsage)
	return nil
}
func sampleTree(root uint32) ([]Sample, error) {
	all, err := processes()
	if err != nil {
		return nil, err
	}
	rows := tree(root, all)
	partial := false
	for i := range rows {
		if err := rows[i].read(); err != nil {
			partial = true
			rows[i].Issue = err.Error()
		}
	}
	if partial {
		_ = fillCounters(rows)
	}
	return rows, nil
}

func fillCounters(rows []Sample) error {
	want := map[uint32]*Sample{}
	for i := range rows {
		if rows[i].Issue != "" {
			want[rows[i].PID] = &rows[i]
		}
	}
	size := uint32(1024 * 1024)
	for size <= 64<<20 {
		buf := make([]byte, size)
		var used uint32
		err := windows.NtQuerySystemInformation(windows.SystemProcessInformation, unsafe.Pointer(&buf[0]), size, &used)
		if errors.Is(err, windows.STATUS_INFO_LENGTH_MISMATCH) {
			size = used + 65536
			continue
		}
		if err != nil {
			return err
		}
		for i := uint32(0); i+uint32(unsafe.Sizeof(windows.SYSTEM_PROCESS_INFORMATION{})) <= used; {
			info := (*windows.SYSTEM_PROCESS_INFORMATION)(unsafe.Pointer(&buf[i]))
			if p := want[uint32(info.UniqueProcessID)]; p != nil && info.CreateTime > 0 && (p.Parent == 0 || p.Parent == uint32(info.InheritedFromUniqueProcessID)) {
				p.Born = uint64(info.CreateTime)
				p.PrivateWS = uint64(info.WorkingSetPrivateSize)
				p.Commit = uint64(info.PrivatePageCount)
				p.CPU = time.Duration(info.KernelTime+info.UserTime) * 100
				p.Issue = ""
			}
			if info.NextEntryOffset == 0 {
				break
			}
			i += info.NextEntryOffset
		}
		return nil
	}
	return errors.New("process table too large")
}
