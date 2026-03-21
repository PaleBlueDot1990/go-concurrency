# Channel Ownership Pattern

## Concept Focus
This exercise demonstrates the **channel ownership** idiom, where the goroutine that creates and writes to a channel also owns it—and is responsible for closing it. Consumers only receive a read-only view.

### Key Takeaways
1. **Owner Responsibilities**: The owner of a channel should: (a) create it, (b) write to it, (c) close it when done. This prevents issues like writing to a closed channel or forgetting to close.
2. **Consumer Receives Read-Only**: The `owner` function returns `<-chan int`, giving the consumer a receive-only channel. The consumer cannot accidentally close or write to it.
3. **Clear Lifecycle**: By confining the channel's full lifecycle (create → write → close) to a single function, the code becomes easier to reason about and less error-prone.

## Code Connection
In `main.go`, the `owner` closure creates an unbuffered channel, spawns a goroutine that sends values `0`–`4` and defers `close(ch)`, then returns the channel as `<-chan int`. The `consumer` closure accepts a `<-chan int`, ranges over it to print each received value, and prints `"Done receieving"` when the channel is drained. In `main`, the pattern is cleanly composed: `ch := owner()` followed by `consumer(ch)`.
