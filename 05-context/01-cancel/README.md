# Context Cancellation: `context.WithCancel`

## Concept Focus
This exercise introduces the `context` package and its most fundamental operation: **cancellation**. A `context.WithCancel` returns a derived context and a `cancel` function that, when called, signals all goroutines listening on that context to stop work.

### Key Takeaways
1. **`context.WithCancel`**: Creates a child context from a parent. Calling the returned `cancel()` function closes the context's `Done()` channel, broadcasting a cancellation signal to all listeners.
2. **Replacing the Done Channel Pattern**: In previous pipeline exercises, a manual `done chan struct{}` was used for cancellation. `context.Context` standardizes this pattern and is the idiomatic Go approach, especially in libraries and APIs.
3. **`ctx.Done()`**: Returns a `<-chan struct{}` that is closed when `cancel()` is called (or the parent is cancelled). Goroutines use `select` with `case <-ctx.Done()` to detect cancellation.
4. **Infinite Generator with Graceful Shutdown**: The generator produces values indefinitely until the consumer signals it to stop—no hardcoded limits needed in the producer.

## Code Connection
In `main.go`, a `generator` closure creates an unbuffered channel and spawns a goroutine that sends incrementing integers forever, using `select` to check `ctx.Done()` on every iteration. In `main`, `context.WithCancel(context.Background())` creates a cancellable context. The consumer ranges over the generator's channel, printing each value, and calls `cancel()` when `n == 5`. This closes `ctx.Done()`, causing the generator goroutine to return and close its channel, which in turn ends the `range` loop cleanly.
