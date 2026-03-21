# sync.Once: Single Initialization

## Concept Focus
This exercise demonstrates `sync.Once`, which guarantees that a given function is executed exactly **once**, regardless of how many goroutines call it. This is ideal for lazy, thread-safe initialization.

### Key Takeaways
1. **`once.Do(f)`**: Ensures `f` is called exactly once, even when invoked concurrently from multiple goroutines. All subsequent calls to `once.Do` are no-ops.
2. **Thread-Safe Initialization**: `sync.Once` is the idiomatic way to perform one-time setup (e.g., loading configuration, opening a database connection, initializing a singleton) in a concurrent environment.
3. **Blocking Until Complete**: If multiple goroutines call `once.Do` simultaneously, all but one will block until the winning goroutine's function completes. This guarantees initialization is fully done before any caller proceeds.

## Code Connection
In `main.go`, a `load` function prints an initialization message. Ten goroutines are spawned, each calling `once.Do(load)`. Despite 10 concurrent invocations, the message `"Run only once initialization function"` is printed exactly once. The `sync.WaitGroup` ensures `main` waits for all goroutines to finish.
