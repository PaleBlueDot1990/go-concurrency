# Fan-Out, Fan-In: Parallel Pipeline Stages

## Concept Focus
This exercise demonstrates **fan-out** and **fan-in**—running multiple instances of a pipeline stage in parallel and merging their results into a single channel.

### Key Takeaways
1. **Fan-Out**: Multiple goroutines read from the **same** input channel. Go channels are safe for concurrent reads—each value is delivered to exactly one reader. This distributes work across parallel workers.
2. **Fan-In (Merge)**: A `merge` function takes multiple input channels and funnels all their values into a single output channel. This collects results from parallel workers back into one stream.
3. **`sync.WaitGroup` for Merge**: Inside `merge`, a goroutine is spawned per input channel. A `WaitGroup` tracks when all input channels are drained, then closes the output channel from a separate goroutine that calls `wg.Wait()`.
4. **Non-Deterministic Output**: Because two `square` workers run in parallel, the order of results in the merged output is non-deterministic—either goroutine may process its value first.

## Code Connection
In `main.go`, `generator(2, 3)` produces two values on a single channel. Two `square` stages (`ch1`, `ch2`) both read from this same input channel (fan-out)—each picks up one value. `merge(ch1, ch2)` spawns a goroutine per input channel to forward values into a shared output channel, using a `WaitGroup` to close the output once both are drained (fan-in). The `main` function ranges over the merged channel and prints each squared result.
