# Pipeline Cancellation with Done Channel

## Concept Focus
This exercise solves a critical problem with pipelines: **goroutine leaks**. When a downstream consumer stops reading early (e.g., it only needs the first result), upstream stages remain blocked trying to send—leaking goroutines forever. The **done channel** pattern provides explicit cancellation.

### Key Takeaways
1. **Goroutine Leak Problem**: In the previous pipeline examples, if the consumer doesn't drain the entire channel, the sending goroutine blocks on its `out <- n` forever and is never garbage collected.
2. **Done Channel**: A `done chan struct{}` is shared across all pipeline stages. When closed, every stage's `select` detects it via `case <-done` and returns immediately, cleaning up the goroutine.
3. **`select` for Cancellation**: Every send and receive in the pipeline is wrapped in a `select` with a `case <-done`. This makes every blocking operation cancellable.
4. **`close(done)` Broadcasts**: Closing a channel delivers a zero-value to **all** receivers simultaneously—making it a clean broadcast cancellation signal across any number of goroutines.
5. **Verifying Cleanup**: `runtime.NumGoroutine()` is called after a short sleep to confirm that all pipeline goroutines have exited after `done` is closed.

## Code Connection
In `main.go`, every pipeline function (`generator`, `square`, `merge`) accepts a `done <-chan struct{}` parameter. Each wraps its channel send in `select { case out <- n: case <-done: return }`. In `main`, only a single value is read from the merged output (`fmt.Println(<-out)`), then `close(done)` is called to cancel all upstream stages. After a brief `time.Sleep`, `runtime.NumGoroutine()` confirms that leaked goroutines have been cleaned up.
