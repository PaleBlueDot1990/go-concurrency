# Buffered Channels

## Concept Focus
This exercise introduces **buffered channels**, which allow a sender to enqueue multiple values without an immediate receiver, up to a specified capacity.

### Key Takeaways
1. **Buffered vs Unbuffered**: `make(chan int, 6)` creates a channel with a buffer of size 6. A sender can push up to 6 values before blocking, unlike an unbuffered channel where every send blocks until a receiver is ready.
2. **Decoupled Timing**: With a buffer, the sender and receiver don't need to rendezvous on every value. The sender can burst-write values ahead of the receiver, which can be useful for smoothing out timing differences.
3. **`defer close(ch)`**: Using `defer` ensures the channel is closed when the sending goroutine exits, even if an error or early return occurs. This is a safer pattern than calling `close` explicitly at the end.

## Code Connection
In `main.go`, a buffered channel `make(chan int, 6)` is created with enough capacity to hold all 6 values. The goroutine sends integers `0`–`5` while printing `"Sending: %d"` for each, then the deferred `close(ch)` fires. The main goroutine ranges over the channel, printing `"Received: %v"` for each value. Because the buffer can hold all values, the sender may finish sending before the receiver starts consuming—observe the print order to see this effect.
