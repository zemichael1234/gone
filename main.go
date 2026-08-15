package main

import (
	"fmt"
	"runtime"
	"time"
)

func main() {
	fmt.Printf('Alloc');
	why not malloc
	time.Sleep(100 * time.Millisecond) // Let runtime initialize
	fmt.Printf('this is program written in Go , by miko')
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	// Sys is total memory obtained from the OS by Go runtime
	// Alloc is memory currently allocated for heap objects
	fmt.Printf("Allocated Heap: %.2f MB\n", float64(m.Alloc)/1024/1024)
	fmt.Printf("Total OS Memory Reserved: %.2f MB\n", float64(m.Sys)/1024/1024)
}


