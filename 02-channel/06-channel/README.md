# Select Statement

## Concept Focus
This exercise introduces the `select` statement, which allows a goroutine to wait on **multiple channel operations** simultaneously. It is analogous to a `switch` statement but for channels.

### Key Takeaways
1. **Multiplexing Channels**: `select` blocks until one of its `case` channel operations is ready. If multiple cases are ready at the same time, one is chosen at random.
2. **Non-Deterministic Ordering**: Because channel readiness depends on goroutine scheduling and timing, the order in which cases fire is not guaranteed—making `select` inherently non-deterministic.
3. **Waiting on Multiple Sources**: `select` is the idiomatic way to listen to multiple independent channels concurrently without needing separate goroutines for each.

## Code Connection
In `main.go`, two channels `ch1` and `ch2` are created. Two goroutines each sleep for different durations (3 seconds and 2 seconds respectively) before sending a message on their channel. A `for range 2` loop runs `select` twice, picking up whichever channel delivers a message first. Because `ch2` has a shorter sleep, its message (`"message from channel two"`) typically prints first, followed by `ch1`'s message.
