# Join Points: `sync.WaitGroup`

## Concept Focus
This exercise introduces `sync.WaitGroup`, the standard way in Go to wait for a collection of goroutines to finish executing. This acts as a "join point."

While `time.Sleep` works for basic demonstrations, it leads to flaky code because you never truly know how long a goroutine will take to run. A `WaitGroup` provides exact synchronization so the `main` goroutine knows precisely when its child goroutines have completed their work.

### Key Takeaways
1. **`wg.Add(n)`**: Called before starting the goroutine(s) to increment the counter by `n` (the number of goroutines you are about to launch).
2. **`wg.Done()`**: Called *inside* the executing goroutine (usually deferred via `defer wg.Done()`) to decrement the counter by 1 when the goroutine finishes its work.
3. **`wg.Wait()`**: Called by the main/coordinating goroutine. This call blocks execution until the internal WaitGroup counter reaches zero, ensuring all tracked goroutines have safely finished.

## Code Connection
In `main.go`, we want to increment a shared `data` integer concurrently inside a goroutine. We configure a `wg sync.WaitGroup` to orchestrate this safely:
- Immediately before starting our goroutine, we register its upcoming execution by adding to the counter: `wg.Add(1)`.
- Inside the goroutine's anonymous function, we use `defer wg.Done()` to guarantee the WaitGroup counter goes back down by 1 whenever the function exits.
- Finally, at the bottom of `main()`, we call `wg.Wait()`. This acts as a barrier, freezing `main` until the `data++` goroutine completes, guaranteeing that `data` holds its final value before we attempt to print it.
