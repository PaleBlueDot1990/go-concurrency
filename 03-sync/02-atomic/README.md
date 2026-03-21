# Atomic Operations: Lock-Free Counters

## Concept Focus
This exercise introduces the `sync/atomic` package, which provides low-level **atomic** operations on primitive types. Atomic operations are performed as a single, indivisible CPU instruction—no mutex needed.

### Key Takeaways
1. **`atomic.AddUint64`**: Atomically increments a `uint64` value. The operation is guaranteed to be safe across concurrent goroutines without any explicit locking.
2. **Atomic vs Mutex**: For simple operations like incrementing a counter, atomics are more performant than a mutex because they avoid the overhead of lock acquisition and goroutine scheduling.
3. **Pointer Argument**: Atomic functions take a pointer (`&counter`) to operate directly on the memory address, ensuring the read-modify-write cycle cannot be interrupted.

## Code Connection
In `main.go`, 50 goroutines each increment a shared `counter` 1,000 times using `atomic.AddUint64(&counter, 1)`. A `sync.WaitGroup` ensures all goroutines complete before the final value is printed. The expected result is exactly `50,000`—and atomic operations guarantee this without a mutex. `runtime.GOMAXPROCS(4)` is set to enable true parallelism across 4 OS threads.
