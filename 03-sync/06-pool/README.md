# sync.Pool: Object Reuse

## Concept Focus
This exercise demonstrates `sync.Pool`, a concurrent-safe pool of reusable objects that reduces the cost of repeated memory allocation and garbage collection.

### Key Takeaways
1. **`sync.Pool`**: Maintains a set of temporary objects that can be individually saved (`Put`) and retrieved (`Get`). Objects that are not retrieved may be garbage-collected at any time.
2. **`New` Function**: The `New` field is a factory function called when `Get` finds the pool empty. It creates a fresh object on demand.
3. **Get/Reset/Put Cycle**: The typical usage pattern is: `Get` an object from the pool, `Reset` it to clear previous state, use it, then `Put` it back for future reuse.
4. **Reducing GC Pressure**: By reusing allocated objects (like `bytes.Buffer`), `sync.Pool` avoids creating short-lived objects that would increase garbage collection overhead—especially important in hot paths like logging.

## Code Connection
In `main.go`, a `sync.Pool` is configured with a `New` function that allocates a `bytes.Buffer`. The `log` function retrieves a buffer via `bufPool.Get()`, type-asserts it to `*bytes.Buffer`, resets it, writes a timestamped debug message, writes to the output, and returns the buffer via `bufPool.Put(b)`. The first call to `log` triggers `New` (printing `"allocating new bytes.Buffer"`), but the second call reuses the pooled buffer—no new allocation message is printed.
