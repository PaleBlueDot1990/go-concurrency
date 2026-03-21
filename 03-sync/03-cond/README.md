# Condition Variable: Signal

## Concept Focus
This exercise introduces `sync.Cond`, a condition variable that allows goroutines to **wait** for a specific condition to become true and be **signaled** when it does. This is useful when goroutines need to coordinate around shared state that changes over time.

### Key Takeaways
1. **`sync.NewCond(&mu)`**: Creates a condition variable backed by a mutex. The mutex protects the shared state being checked in the condition.
2. **`c.Wait()`**: Atomically releases the lock, suspends the goroutine, and re-acquires the lock when woken up. It must always be called inside a `for` loop that re-checks the condition, because spurious wake-ups can occur.
3. **`c.Signal()`**: Wakes up **one** goroutine waiting on the condition. Use this when only one waiter needs to be notified (as opposed to `Broadcast` which wakes all).
4. **Check-in-a-Loop Pattern**: `for len(sharedRsc) == 0 { c.Wait() }` is the canonical pattern—never use a bare `if` because the condition may not hold when the goroutine re-acquires the lock.

## Code Connection
In `main.go`, a goroutine waits for `sharedRsc` (a map) to have at least one entry. It acquires the lock, enters the wait loop, and suspends via `c.Wait()`. The main goroutine then locks the mutex, adds `"rsc1": "foo"` to the map, calls `c.Signal()` to wake the waiting goroutine, and unlocks. The woken goroutine re-checks the condition, finds the map non-empty, prints the value, and exits.
