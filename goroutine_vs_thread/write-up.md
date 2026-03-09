# Goroutines vs Threads memory consumption

"A goroutine is a lightweight thread managed by the Go runtime."

Usually, that's what we can find in most books and articles about goroutines. 

Find the code in [goroutine_vs_thread](https://github.com/iliamunaev/goroutine-internals/tree/main/goroutine_vs_thread)

## Goroutines and Threads Memory Consumption

I decided to calculate the real memory consumption of the Go program that spawns 100,000 goroutines (aka lightweight threads). In addition, I provided the approximate equivalent of the C program's memory usage. 

If you are familiar with the [Dining philosophers problem](https://en.wikipedia.org/wiki/Dining_philosophers_problem), you may imagine how many mutexes I used to "feed" (to synchronize) 200 philosophers (threads). So, honestly, it wouldn't be possible to even run a program with 100,000 ones. 
Check it here - [Threads-Linux-Philosophers](https://github.com/iliamunaev/Threads-Linux-Philosophers/blob/master/philo/init_mutexes_1.c).


## The Stack Size: Default and Minimum

I found that [the stack size limit](https://man7.org/linux/man-pages/man3/pthread_create.3.html) is 8 MB.

You may check it in your terminal, as well:
```bash
ulimit -s  # 8192 KB
```

And the minimum amount of stack space that is required to start a thread - [PTHREAD_STACK_MIN](https://man7.org/linux/man-pages/man3/pthread_attr_setstacksize.3.html) is 16 KB.

## Goroutines memory consumption calculation 

I measured three memory states:
1. Before goroutines exist
2. While all goroutines are spawned and blocked
3. After goroutines are released


```go 
package main

import (
    "fmt"
    "runtime"
    "sync"
)

const (
    numGoroutines = 100_000
    KiB = 1024
    MiB = 1024 * KiB
    GiB = 1024 * MiB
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

    // Mesurment #1
    memBefore := readMem()

    for range numGoroutines {
        go func() {
            ready.Done()
 <-start       // block goroutine stays alive
            done.Done()
 }()
 }

    ready.Wait()

    // Mesurment #2
    memBlocked := readMem()
    live := runtime.NumGoroutine()

    close(start)
    done.Wait()

    // Mesurment #3
    memAfter := readMem()

    // ... the full code in the repo
}
```

My output is:

```bash
--- Goroutines memory usage ---
Spawned:            100000
Live goroutines:    100001
Before:
  Alloc:    0.17 MB
  StackSys: 0.38 MB
  HeapSys:  7.62 MB
  Sys:      11.83 MB
Blocked:
  Alloc:    57.57 MB
  StackSys: 195.88 MB
  HeapSys:  72.09 MB
  Sys:      275.45 MB
After:
  Alloc:    46.96 MB
  StackSys: 2.22 MB
  HeapSys:  265.78 MB
  Sys:      275.45 MB

Approx stack-related cost per goroutine: 2.00 KB
Approx total runtime cost per goroutine (Sys delta): 2.70 KB

--- Pthread equivalent ---
Default pthread stack (8 MiB) × 100000 = 781 GiB
Minimum pthread stack (16 KiB) × 100000 = 1.53 GiB

--- Diff ---
A goroutine stack is approximately 4092x smaller than a default pthread stack
```

## Results 

Go showed about 195.9 MiB of stack memory with 100,000 blocked goroutines. It is approximately 2.0 KiB per goroutine. Compared to 100,000 Linux pthreads would require about 781 GiB of virtual stack space at the common 8 MiB default. It is nearly 1.53 GiB at the 16 KiB minimum stack size.

---

_PS: the write-up was written WITHOUT AI assistance. It is crucial for me not to produce garbage and flash it out to the internet._