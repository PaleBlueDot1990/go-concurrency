# Ranging Over Channels and Closing

## Concept Focus
This exercise demonstrates how to iterate over values sent through a channel using `range`, and why **closing** a channel is essential to signal that no more values will be sent.

### Key Takeaways
1. **`range` on a Channel**: `for v := range ch` continuously receives values from `ch` until the channel is closed. It is the idiomatic way to consume a stream of values from a channel.
2. **Closing a Channel**: `close(ch)` signals to all receivers that no more data will be sent. Without closing, a `range` loop would block forever waiting for the next value, causing a **deadlock**.
3. **Producer-Consumer Pattern**: This code showcases a simple producer-consumer setup—one goroutine produces values and the main goroutine consumes them.

## Code Connection
In `main.go`, an unbuffered `chan int` is created. A goroutine sends integers `0` through `5` into the channel using a `for i := range 6` loop, then calls `close(ch)` to indicate completion. The main goroutine uses `for v := range ch` to receive and print each value. Once the channel is closed and drained, the range loop exits cleanly.
