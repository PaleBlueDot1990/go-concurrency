# Context with Deadline: `context.WithDeadline`

## Concept Focus
This exercise demonstrates `context.WithDeadline`, which automatically cancels a context at a specific **absolute point in time**. It also shows how a goroutine can proactively check the deadline before starting expensive work.

### Key Takeaways
1. **`context.WithDeadline`**: Creates a context that is automatically cancelled at the specified `time.Time`. If the work isn't done by then, `ctx.Done()` fires.
2. **Proactive Deadline Check**: Before starting expensive computation, you can call `ctx.Deadline()` to retrieve the deadline and compare it against the estimated time the work will take. If there's not enough time, bail out early instead of wasting resources.
3. **`defer cancel()`**: Even with a deadline-based context, you should always `defer cancel()` to release resources immediately if the function returns before the deadline.
4. **Closed Channel = Zero Value**: When the `compute` goroutine returns without sending (because the deadline is too tight), the channel is closed and `<-ch` returns the zero value with `ok == false`, letting the consumer detect that no result was produced.

## Code Connection
In `main.go`, a deadline is set to 10ms from now. The `compute` closure spawns a goroutine that first checks whether the deadline allows enough time for its 50ms operation: `deadline.Sub(time.Now().Add(50 * time.Millisecond)) < 0`. Since 10ms < 50ms, this check fails—the goroutine prints `"not sufficient time given... terminating"` and returns without sending any data. Back in `main`, `d, ok := <-ch` receives with `ok == false`, so nothing is printed. If the deadline were increased (e.g., to 200ms), the goroutine would complete the work and send the result.
