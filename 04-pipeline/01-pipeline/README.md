# Pipeline Basics: Generator and Stage Functions

## Concept Focus
This exercise introduces the **pipeline pattern** in Go—a series of stages connected by channels, where each stage is a goroutine that receives values from an upstream channel, processes them, and sends results to a downstream channel.

### Key Takeaways
1. **Generator Function**: A function that produces values and sends them on a channel. It owns the channel—creates it, writes to it, closes it—and returns a receive-only `<-chan`. This is the pipeline's **source**.
2. **Stage Function**: A function that takes a `<-chan` as input, transforms each value, and sends results on a new output `<-chan`. Stages are composable—you can chain them arbitrarily.
3. **Composability**: Because each stage has the same shape (`<-chan int` in → `<-chan int` out), stages can be nested: `square(square(generator(2, 3)))` creates a three-stage pipeline where values are squared twice.
4. **Automatic Cleanup**: Each stage closes its output channel when the input channel is drained, causing the downstream `range` loop to exit cleanly—propagating termination through the entire pipeline.

## Code Connection
In `main.go`, `generator(2, 3)` spawns a goroutine that sends `2` and `3` onto a channel, then closes it. `square(in)` spawns a goroutine that reads each value from `in`, squares it, sends the result on a new channel, and closes the output when done. In `main`, `square(square(generator(2, 3)))` chains these: `2, 3` → `4, 9` → `16, 81`. The `range` loop in `main` prints the final results.
