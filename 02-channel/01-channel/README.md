# Channel Basics: Send and Receive

## Concept Focus
This exercise introduces **channels**, Go's primary mechanism for communication between goroutines. A channel lets one goroutine send a value and another goroutine receive it, providing both data transfer and synchronization.

### Key Takeaways
1. **Creating a Channel**: `make(chan int)` creates an unbuffered channel of type `int`. Unbuffered channels block the sender until a receiver is ready, and vice versa—this guarantees synchronization without explicit locks.
2. **Sending and Receiving**: The `<-` operator is used for both directions:
   - `ch <- value` sends a value into the channel.
   - `value := <-ch` receives a value from the channel.
3. **Implicit Synchronization**: Because the channel is unbuffered, `r := <-ch` in `main` will block until the goroutine completes its computation and sends the result. This replaces the need for `time.Sleep` that was used in earlier goroutine examples.

## Code Connection
In `main.go`, an unbuffered `chan int` is created. An anonymous goroutine receives two arguments (`1` and `2`), computes their sum, and sends the result onto the channel via `ch <- c`. Meanwhile, the main goroutine blocks on `r := <-ch` until the value arrives, then prints it. The channel acts as both a data pipe and a synchronization point—no sleep or wait group needed.
