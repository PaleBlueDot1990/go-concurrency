# Condition Variable: Broadcast

## Concept Focus
This exercise builds on `sync.Cond` by demonstrating `Broadcast`, which wakes **all** waiting goroutines at once—in contrast to `Signal`, which wakes only one.

### Key Takeaways
1. **`c.Broadcast()`**: Wakes up every goroutine currently blocked on `c.Wait()`. This is useful when a state change is relevant to multiple waiters simultaneously.
2. **Different Wait Conditions**: Each goroutine can check a different condition on the same shared state. After a `Broadcast`, every waiter re-acquires the lock and re-evaluates its own condition independently.
3. **Signal vs Broadcast**: Use `Signal` when only one waiter should proceed (e.g., a single consumer). Use `Broadcast` when all waiters need to re-evaluate (e.g., configuration reload, state transitions affecting multiple consumers).

## Code Connection
In `main.go`, two goroutines wait on different conditions: the first waits for `len(sharedRsc) < 1` to become false (at least 1 entry), and the second waits for `len(sharedRsc) < 2` to become false (at least 2 entries). The main goroutine adds both `"rsc1": "foo"` and `"rsc2": "bar"` to the map, then calls `c.Broadcast()` to wake both waiters. Each goroutine re-checks its own condition, reads its respective key, and prints the value.
