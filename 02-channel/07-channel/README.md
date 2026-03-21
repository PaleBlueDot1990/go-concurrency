# Select with Timeout

## Concept Focus
This exercise demonstrates how to combine `select` with `time.After` to implement a **timeout** on a channel operation, preventing a goroutine from waiting indefinitely.

### Key Takeaways
1. **`time.After` Returns a Channel**: `time.After(d)` returns a `<-chan time.Time` that receives a value after duration `d`. This makes it directly usable as a `select` case.
2. **Timeout Pattern**: By including a `case <-time.After(...)` alongside a data channel case, you can set an upper bound on how long to wait for a response. If the data doesn't arrive in time, the timeout case fires.
3. **Avoiding Deadlocks**: Without a timeout, a read on a channel that never receives data would block forever. The timeout pattern makes your code resilient to slow or unresponsive producers.

## Code Connection
In `main.go`, a goroutine sleeps for 2 seconds before sending `"one"` on the channel. Meanwhile, `select` waits on two cases: a receive from `ch` and a `time.After(1 * time.Second)` timeout. Since the goroutine takes 2 seconds but the timeout is only 1 second, the timeout case fires first, printing `"timeout"`. Changing the sleep or timeout durations would alter which case wins.
