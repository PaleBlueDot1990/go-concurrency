# Goroutines and Closures

## Concept Focus
This exercise demonstrates how goroutines interact with closures and external variables, particularly focusing on passing references securely.

An anonymous function started as a goroutine can access variables defined in the outer scope (i.e., a closure).

### Key Takeaways
1. **Variable Capture**: Goroutines launched as anonymous functions can capture and modify variables (like `i`) from the surrounding block. 
2. **Passing WaitGroup by Pointer**: It is critical that synchronization primitives like `sync.WaitGroup` are passed *by pointer* (`*sync.WaitGroup`), not by value. If passed by value, the goroutine receives a copy of the WaitGroup, and calling `wg.Done()` on the copy will **not** decrement the original WaitGroup being watched by `wg.Wait()`, leading to a program deadlock.

## Code Connection
In `main.go`, the `incr` anonymous function launches a goroutine that modifies the local variable `i`. This demonstrates closures, as the inner goroutine function happily accesses the outer scoped `i` variable long after the outer `incr` function has already returned. 

Additionally, note how `incr` strictly accepts a `*sync.WaitGroup` pointer (`wg *sync.WaitGroup`), and it is called via `incr(&wg)`. This guarantees that the background goroutine calls `wg.Done()` on the *exact same* WaitGroup instance that the main thread is blocking on via `wg.Wait()`.
