# Goroutine Basics: `go` Keyword

## Concept Focus
This exercise demonstrates the fundamental way to start concurrent execution in Go: the `go` keyword.

When you prefix a function or method call with `go`, Go schedules that function to run as an independent concurrent task, known as a **goroutine**.

### Key Takeaways
1. **Starting Goroutines**: You can start a goroutine using:
   - A direct named function call: `go fun("goroutine-1")`
   - An anonymous function (closure): `go func() { fun("goroutine-2") }()`
   - A function value/variable: `go fv("goroutine-3")`
2. **Main Goroutine Lifetime**: The `main` function is itself a goroutine. If the `main` goroutine exits, the program terminates immediately, destroying all other running goroutines. This is why `time.Sleep` is temporarily used here—to give the spawned goroutines some time to execute before the program exits. (Later exercises will show better synchronization techniques like `sync.WaitGroup`).

## Code Connection
In `main.go`, we define a simple `fun(s string)` function that prints a string 3 times. We then invoke it concurrently in different ways:
- **`go fun("goroutine-1")`**: A direct goroutine invocation.
- **`go func() { fun("goroutine-2") }()`**: Wrapping the call inside an anonymous function and immediately executing it as a goroutine.
- **`go fv("goroutine-3")`**: Assigning the function to a variable `fv` and then running it as a goroutine.

Finally, `time.Sleep(100 * time.Millisecond)` is called at the end to ensure the main function stays alive long enough for all three background tasks to finish printing.
