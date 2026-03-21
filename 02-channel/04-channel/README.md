# Directional Channels

## Concept Focus
This exercise demonstrates **directional channel types**, which restrict a channel to either send-only or receive-only within a function signature. This provides compile-time safety and clearly communicates intent.

### Key Takeaways
1. **Send-Only Channel**: `chan<- string` declares a channel that can only be sent to. Attempting to receive from it will result in a compile-time error.
2. **Receive-Only Channel**: `<-chan string` declares a channel that can only be received from. Attempting to send to it will result in a compile-time error.
3. **Implicit Conversion**: A bidirectional `chan string` is automatically convertible to either `chan<-` or `<-chan` when passed to a function, but not the other way around. This lets you create a bidirectional channel in `main` and safely narrow its permissions in helper functions.
4. **Pipeline Pattern**: Directional channels naturally enable building pipelines—one function generates data, another relays or transforms it, and the final consumer reads the result.

## Code Connection
In `main.go`, two bidirectional channels `ch1` and `ch2` are created. `genMsg(ch1)` accepts `ch1` as `chan<- string` (send-only) and writes `"message"` into it. `relayMsg(ch1, ch2)` accepts `ch1` as `<-chan string` (receive-only) and `ch2` as `chan<- string` (send-only), reading from one and forwarding to the other. Finally, `main` receives from `ch2` and prints the relayed message. The directional types enforce that each function can only perform its intended operation.
