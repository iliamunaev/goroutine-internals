# goroutine-internals:

## G:M:P model

G - goroutine
M - OS thread
P - context (processor)

## Work stealing vs Fair schaduling

Work stealing strateg is the algorithm used for multiplexing goroutines onto OS threads.

Fair scheduling is a naive strstegy for sharing work across many processors.

x/n tasks for each processor, where x - number of tasck, n - number of processors

But Work stealing following basics rules:
- fork - add task to the tail of the deque thread
- if thread is idle - steal work from the head of the dequeue assosiated with some other random thread
- pop of the thread's own deque
- if thread is empty - stall at a join, steal work from a random thread ass with the deque



## Fork-join model
Those of you familiar with C may be considering drawing a comparison between this model and the fork
function. The fork-join model is a logical model of how concurrency is performed. It does describe a C pro‐
gram that calls fork and then wait, but only at a logical level. The fork-join model says nothing about how
memory is managed.

go command is fork
sync package is join





