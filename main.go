package main

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

func memoryUsage() {
	data, err := os.ReadFile("/proc/self/status")
	if err != nil {
		fmt.Println("Memory error:", err)
		return
	}

	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "VmRSS:") {
			fmt.Println("RAM:", line)
			return
		}
	}
}

func cpuUsage() {
	data, err := os.ReadFile("/proc/self/stat")
	if err != nil {
		fmt.Println("CPU error:", err)
		return
	}

	fields := strings.Fields(string(data))

	if len(fields) < 17 {
		fmt.Println("CPU error: invalid /proc/self/stat")
		return
	}

	utime, _ := strconv.ParseUint(fields[13], 10, 64)
	stime, _ := strconv.ParseUint(fields[14], 10, 64)

	totalCPU := utime + stime

	time.Sleep(1 * time.Second)

	data, err = os.ReadFile("/proc/self/stat")
	if err != nil {
		fmt.Println("CPU error:", err)
		return
	}

	fields = strings.Fields(string(data))

	utime2, _ := strconv.ParseUint(fields[13], 10, 64)
	stime2, _ := strconv.ParseUint(fields[14], 10, 64)

	totalCPU2 := utime2 + stime2

	cpuTicks := totalCPU2 - totalCPU

	// Linux normally uses 100 clock ticks per second.
	cpuPercent := float64(cpuTicks)

	fmt.Printf("CPU: %.2f%%\n", cpuPercent)
}

func monitor() {
	for {
		memoryUsage()
		cpuUsage()
		fmt.Println("--------------------")
		time.Sleep(5 * time.Second)
	}
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello from Go miko!")
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Println("Go server listening on portt", port)

	go monitor()

	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		fmt.Println("Server error:", err)
	}
}