package main

import (
	"fmt"
	"runtime"
	"sync"
)

const (
	numGoroutines = 100_000
	KiB           = 1024
	MiB           = 1024 * KiB
	GiB           = 1024 * MiB
)

type memSnapshot struct {
	Alloc    uint64
	Sys      uint64
	StackSys uint64
	HeapSys  uint64
}

func readMem() memSnapshot {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return memSnapshot{
		Alloc:    m.Alloc,
		Sys:      m.Sys,
		StackSys: m.StackSys,
		HeapSys:  m.HeapSys,
	}
}

func printMem(label string, m memSnapshot) {
	fmt.Printf("%s\n", label)
	fmt.Printf("  Alloc:    %.2f MB\n", float64(m.Alloc)/MiB)
	fmt.Printf("  StackSys: %.2f MB\n", float64(m.StackSys)/MiB)
	fmt.Printf("  HeapSys:  %.2f MB\n", float64(m.HeapSys)/MiB)
	fmt.Printf("  Sys:      %.2f MB\n", float64(m.Sys)/MiB)
}

func main() {
	start := make(chan struct{})
	var ready sync.WaitGroup
	var done sync.WaitGroup

	ready.Add(numGoroutines)
	done.Add(numGoroutines)

	memBefore := readMem()

	for range numGoroutines {
		go func() {
			ready.Done()
			<-start       // block goroutine stays alive
			done.Done()
		}()
	}

	ready.Wait()

	memBlocked := readMem()
	live := runtime.NumGoroutine()

	close(start)
	done.Wait()

	memAfter := readMem()

	fmt.Println("--- Goroutines memory usage ---")
	fmt.Printf("Spawned:            %d\n", numGoroutines)
	fmt.Printf("Live goroutines:    %d\n", live)
	printMem("Before:", memBefore)
	printMem("Blocked:", memBlocked)
	printMem("After:", memAfter)

	fmt.Printf(
		"\nApprox stack-related cost per goroutine: %.2f KB\n",
		float64(memBlocked.StackSys-memBefore.StackSys)/numGoroutines/KiB,
	)

	fmt.Printf(
		"Approx total runtime cost per goroutine (Sys delta): %.2f KB\n",
		float64(memBlocked.Sys-memBefore.Sys)/numGoroutines/KiB,
	)

	fmt.Println("\n--- Pthread equivalent ---")
	const pthreadDefaultStack = float64(8 * MiB)   // Linux/glibc default
	const pthreadMinStack = 16 * KiB      // PTHREAD_STACK_MIN (Linux systems)

	fmt.Printf("Default pthread stack (8 MiB) × %d = %.0f GiB\n",
		numGoroutines, float64(numGoroutines*pthreadDefaultStack)/GiB)
	fmt.Printf("Minimum pthread stack (16 KiB) × %d = %.2f GiB\n",
		numGoroutines, float64(numGoroutines*pthreadMinStack)/GiB)

	fmt.Println("\n--- Diff ---")

	goroutineStack := float64(memBlocked.StackSys-memBefore.StackSys) / float64(numGoroutines)

	fmt.Printf("A goroutine stack is approximately %.0fx smaller than a default pthread stack\n",
		pthreadDefaultStack/goroutineStack)
}