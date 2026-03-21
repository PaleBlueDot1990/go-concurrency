# Select with Default (Non-Blocking)

## Concept Focus
This exercise demonstrates the `default` case in a `select` statement, which makes channel operations **non-blocking**. Instead of waiting for a channel to be ready, the `default` branch executes immediately if no channel case is available.

### Key Takeaways
1. **Non-Blocking Receive**: Adding a `default` case to `select` means the select will never block. If no channel has data ready, the `default` case runs immediately.
2. **Polling Pattern**: Combined with a loop and a sleep, `select` with `default` enables a polling-style approach—check if data is available, and if not, do other work before checking again.
3. **Timing Sensitivity**: Whether the channel case or `default` fires depends on the relative timing between the sender's sleep and the receiver's loop cadence. This makes the output non-deterministic.

## Code Connection
In `main.go`, a goroutine sends `"message"` on the channel 3 times, sleeping 1 second between each send. The main goroutine loops twice, each time running a `select`: if a message is ready on `ch`, it prints it; otherwise, the `default` case prints `"no message recieved"`. After each iteration, `"processing.."` is printed and the loop sleeps for 1.5 seconds. The interplay between the 1-second send interval and the 1.5-second loop interval determines whether each iteration receives a message or hits the default.
