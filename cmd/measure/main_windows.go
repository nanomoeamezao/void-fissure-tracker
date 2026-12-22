package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type Reading struct {
	Time                 time.Time
	Host, WebView, Total Totals
	Processes            []Sample
}

func waitPID(name string) uint32 {
	deadline := time.Now().Add(10 * time.Minute)
	for time.Now().Before(deadline) {
		all, err := processes()
		if err != nil {
			log.Fatal(err)
		}
		for _, p := range all {
			if strings.EqualFold(name, p.Name) {
				return p.PID
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	log.Fatal("timed out waiting for ", name)
	return 0
}
func main() {
	pid := flag.Uint("pid", 0, "host PID")
	name := flag.String("wait-for", "", "wait for executable name")
	phase := flag.String("phase", "active", "recording name")
	duration := flag.Duration("duration", 150*time.Second, "observation period")
	flag.Parse()
	if (*pid == 0) == (*name == "") || filepath.Base(*phase) != *phase || *duration <= 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := os.MkdirAll("dist/measurements", 0755); err != nil {
		log.Fatal(err)
	}
	root := uint32(*pid)
	if *name != "" {
		root = waitPID(*name)
	}
	f, err := os.Create(filepath.Join("dist", "measurements", *phase+".jsonl"))
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	start := time.Now()
	var prev []Sample
	var last time.Time
	var born uint64
	cpus := runtime.NumCPU()
	for {
		now := time.Now()
		rows, err := sampleTree(root)
		if err != nil {
			log.Fatal(err)
		}
		if len(rows) == 0 || born != 0 && rows[0].Born != born {
			fmt.Println("host exited")
			return
		}
		born = rows[0].Born
		dt := now.Sub(last)
		split := min(len(prev), 1)
		point := Reading{now, total(prev[:split], rows[:1], dt, cpus), total(prev[split:], rows[1:], dt, cpus), total(prev, rows, dt, cpus), rows}
		if err = enc.Encode(point); err != nil {
			log.Fatal(err)
		}
		if last.IsZero() || now.Sub(start) >= *duration {
			fmt.Printf("%s PID %d, %d processes, %.1f MiB private, %.1f MiB commit, partial=%t\n", *phase, root, len(rows), point.Total.PrivateMiB, point.Total.CommitMiB, point.Total.Partial)
		}
		if now.Sub(start) >= *duration {
			return
		}
		prev = rows
		last = now
		<-ticker.C
	}
}
