# Context with Timeout: `context.WithTimeout`

## Concept Focus
This exercise demonstrates `context.WithTimeout`, a convenience wrapper around `context.WithDeadline` that specifies a **duration** rather than an absolute time. It shows how to apply context-based timeouts to real HTTP requests.

### Key Takeaways
1. **`context.WithTimeout`**: Equivalent to `context.WithDeadline(parent, time.Now().Add(duration))`. It creates a context that cancels automatically after the given duration elapses.
2. **Context in HTTP Requests**: `req.WithContext(ctx)` attaches a context to an HTTP request. If the context expires before the server responds, the request is cancelled and `http.DefaultClient.Do` returns a deadline-exceeded error.
3. **Real-World Timeout Pattern**: In production services, every outbound HTTP call should have a timeout to prevent a slow or unresponsive server from blocking the caller indefinitely.
4. **Graceful Error Handling**: When the timeout fires, the error is logged and the function returns cleanly—no panics or hanging goroutines.

## Code Connection
In `main.go`, an HTTP GET request is created for `"https://andcloud.io"`. A context with a 100ms timeout is derived from the request's existing context and re-attached via `req.WithContext(ctx)`. If the server doesn't respond within 100ms, `http.DefaultClient.Do(req)` returns an error containing `"context deadline exceeded"`, which is logged. If the response arrives in time, its body is streamed to stdout via `io.Copy`. `defer cancel()` ensures resources are freed regardless of outcome.
