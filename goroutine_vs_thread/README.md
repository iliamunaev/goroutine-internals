# Goroutine vs Thread Memory consumption

I decided to calculate the real memory consumption of the Go program that spawns 100,000 goroutines (aka lightweight threads). In addition, I provided the approximate equivalent of the C program's memory usage. 

As a result, Go showed about 195.9 MiB of stack memory with 100,000 bloked goroutines. It is approximately 2.0 KiB per goroutine. Compared to 100,000 Linux pthreads would require about 781 GiB of virtual stack space at the common 8 MiB default. It is nearly 1.53 GiB at the 16 KiB minimum stack size.
