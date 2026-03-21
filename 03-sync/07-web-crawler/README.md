# Concurrent Web Crawler

## Concept Focus
This exercise ties together multiple concurrency concepts—goroutines, channels, and shared state—into a practical **concurrent web crawler** that fetches web pages and extracts links in parallel.

### Key Takeaways
1. **Fan-Out Pattern**: For each page fetched, new goroutines are spawned for every undiscovered link, fanning out the work across many concurrent fetchers.
2. **Channel as Work Collector**: A single `chan *result` collects results from all fetcher goroutines back to the main coordinator loop—no need for complex locking on the results.
3. **Deduplication with a Map**: A `fetched` map tracks which URLs have already been visited, preventing infinite loops and redundant work. The map is accessed only from the coordinator goroutine, avoiding race conditions.
4. **Depth-Limited Crawling**: The `depth` parameter limits how many levels of links are followed, preventing the crawler from running indefinitely.
5. **Dynamic Counter**: The `fetching` counter tracks how many fetch goroutines are still outstanding. It increments when new work is dispatched and decrements when a result is received—when it hits `0`, all work is done.

## Code Connection
In `main.go`, `Crawl` starts by launching a `fetch` goroutine for the seed URL. The main loop receives results from the channel, prints discovered URLs, and for each result with `depth > 0`, spawns new `fetch` goroutines for unseen links (incrementing `fetching`). Each completed fetch decrements `fetching` via the loop condition. The `findLinks` function performs an HTTP GET, parses the HTML, and `visit` recursively extracts all `<a href="...">` links. `runtime.GOMAXPROCS(runtime.NumCPU())` maximizes parallelism across all available CPU cores.
