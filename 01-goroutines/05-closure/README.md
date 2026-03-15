# The Loop Variable Capture Problem

## Concept Focus
This exercise highlights one of the most common gotchas in Go concurrency: capturing a loop variable inside a goroutine.

When launching goroutines inside a `for` loop, the `i` loop variable is shared by all goroutines (prior to Go 1.22 semantics). Because goroutines execute asynchronously, the `for` loop usually finishes iterating before the goroutines even start. By the time the goroutines print `i`, it has often already reached its final value.

### Key Takeaways
1. **The Problem**: A closure captures the *reference* to the variable `i`, not its value at the time the goroutine is created. As the loop increments `i`, the shared reference changes for all goroutines that haven't evaluated it yet.
2. **The Solution**: Pass the loop variable as an argument to the anonymous goroutine function: `go func(val int) { fmt.Println(val) }(i)`. This effectively scopes the value and passes a *copy* of it by value into the goroutine at the moment of creation, safely isolating it from the ongoing `for` loop.

*(Note: Starting from Go 1.22, the semantics of `for` loops have changed to natively scope loop variables per iteration, mitigating this issue. However, understanding this historically critical trap is essential for maintaining older Go code.)*

## Code Connection
In `main.go`, we iterate `i` from `1` to `3`. If we simply used `fmt.Println(i)` directly inside an empty-argument goroutine `go func()`, we would likely see the number `4` printed three times because all goroutines would share the single dynamically updating `i` reference.

Instead, the code avoids this trap by defining the anonymous function with an argument (`func(i int)`) and immediately passing the current loop value (`}(i)`). This copies the exact value of `i` for that specific iteration directly into the newly spawned goroutine's isolated execution stack.
