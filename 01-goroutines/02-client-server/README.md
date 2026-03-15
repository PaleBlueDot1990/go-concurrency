# Concurrent Network Handling

## Concept Focus
This exercise demonstrates how goroutines naturally map to handling multiple independent, concurrent network connections.

In typical synchronous servers, a standard loop handling connections blocks until the current connection is fully serviced and closed before accepting the next one. This prevents multiple clients from interacting with the server simultaneously.

### Key Takeaways
1. **Per-Connection Goroutine**: By wrapping the connection handler inside a goroutine (`go handleConn(conn)`), the server can immediately loop back and accept the next incoming connection.
2. **Infinite Scaling (Almost)**: Goroutines are extremely lightweight compared to OS-level threads. A Go server can easily handle thousands (or even millions) of simultaneous connections by casually spawning a new goroutine for every `net.Conn` accepted from the listener.

## Code Connection
Currently, `server/main.go` runs an infinite loop calling `listener.Accept()` to receive connections. However, it calls `handleConn(conn)` **synchronously**. Because `handleConn` also contains an infinite loop (writing responses every second), the server gets stuck permanently handling the first client and cannot physically accept any others!

To fix this and apply the core concurrency concept, you need to change `handleConn(conn)` to **`go handleConn(conn)`**. This simple change spinning off a background goroutine per connection instantly allows the `listener.Accept()` loop to continue, thus supporting multiple simultaneous clients using our `client/main.go` dialer.
