# Mutex: Protecting Shared State

## Concept Focus
This exercise demonstrates `sync.Mutex`, Go's mutual exclusion lock, which ensures that only one goroutine can access a critical section of code at a time—preventing **data races** on shared variables.

### Key Takeaways
1. **Data Races**: When multiple goroutines read and write the same variable concurrently without synchronization, the result is unpredictable. This is a data race.
2. **`sync.Mutex`**: Calling `mu.Lock()` acquires the lock; only one goroutine can hold it at a time. All other goroutines calling `mu.Lock()` will block until the holder calls `mu.Unlock()`.
3. **`defer mu.Unlock()`**: Using `defer` to unlock guarantees the mutex is released even if the function panics, preventing deadlocks.
4. **`runtime.GOMAXPROCS(4)`**: Forces Go to use 4 OS threads, increasing the likelihood of true parallel execution and exposing race conditions that might hide on a single thread.

## Code Connection
In `main.go`, a shared `balance` variable is accessed by 200 goroutines—100 depositing `+1` and 100 withdrawing `-1`. Both `deposit` and `withdrawal` closures protect the `balance` update with `mu.Lock()` / `defer mu.Unlock()`. A `sync.WaitGroup` ensures `main` waits for all goroutines to finish before printing. The expected final balance is `0`—without the mutex, the result would be unpredictable due to race conditions.
