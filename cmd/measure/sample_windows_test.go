package main

import (
	"os"
	"slices"
	"testing"
	"time"
)

func TestCounterFallback(t *testing.T) {
	p := Sample{PID: uint32(os.Getpid())}
	if err := p.read(); err != nil {
		t.Fatal(err)
	}
	group := []Sample{{PID: p.PID, Issue: "denied"}, {PID: 0xfffffffc, Issue: "denied"}}
	if err := fillCounters(group); err != nil {
		t.Fatal(err)
	}
	if group[0].Born != p.Born || group[0].PrivateWS == 0 || group[0].Commit == 0 || group[0].Issue != "" || group[1].Issue == "" {
		t.Fatal(p, group)
	}
}

func TestAttribution(t *testing.T) {
	ps := []Sample{{PID: 30, Parent: 20}, {PID: 20, Parent: 10}, {PID: 10, Parent: 100}, {PID: 40, Parent: 41}}
	got := tree(10, ps)
	var ids []uint32
	for _, p := range got {
		ids = append(ids, p.PID)
	}
	slices.Sort(ids)
	if !slices.Equal(ids, []uint32{10, 20, 30}) {
		t.Fatal(got)
	}
}
func TestReuse(t *testing.T) {
	a := []Sample{{PID: 10, Born: 12, CPU: time.Second * 15}}
	b := []Sample{{PID: 10, Born: 13, CPU: time.Second}}
	if n := total(a, b, time.Second, 16); n.CPUPercent != 0 {
		t.Fatal(n)
	}
}
func TestTotals(t *testing.T) {
	a := []Sample{{PID: 10, Born: 12, CPU: time.Second}, {PID: 20, Born: 13}}
	b := []Sample{{PID: 10, Born: 12, CPU: time.Second * 2, PrivateWS: 30 << 20}, {PID: 20, Born: 13, PrivateWS: 70 << 20}}
	n := total(a, b, time.Second*10, 16)
	if n.CPUPercent != 0.625 || n.PrivateMiB != 100 {
		t.Fatal(n)
	}
}
func TestUnavailable(t *testing.T) {
	if n := total(nil, []Sample{{PID: 12, Issue: "denied"}}, time.Second, 16); !n.Partial {
		t.Fatal(n)
	}
}
func TestNewChildCPU(t *testing.T) {
	one := []Sample{{PID: 1, Born: 1, CPU: time.Second}}
	two := []Sample{{PID: 1, Born: 1, CPU: 2 * time.Second}, {PID: 2, Born: 2, CPU: time.Second / 2}}
	if !total(nil, one, 0, 16).CPUIncomplete || !total(one, two, time.Second, 16).CPUIncomplete || total(two, two, time.Second, 16).CPUIncomplete {
		t.Fatal("startup or new child reported as fully measured")
	}
}
