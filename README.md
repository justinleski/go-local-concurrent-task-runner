# Local Concurrent Task Runner

A concurrent HTTP health checker written in Go that measures the availability and response latency of external websites. Built to explore Go's concurrency model in preparation for developing a distributed job scheduler.

## Architecture

- **Producer:** Reads URLs from a file and submits them to a bounded jobs channel.
- **Worker pool:** Processes HTTP requests concurrently.
- **Consumer:** Receives and displays results.

## Key Learnings

- **Goroutines:** allow for concurrent (and also some dgeree of parallel) execution. Multiplexed onto OS threads
- **Channels:** are both buffered and unbuffered; buffered channels are essentially a bounded FIFO queue. Unbuffered channels are like direct communication between goroutines
- **WaitGroups:** is a counter, thread safe, that blocks until a group of goroutines are finished
- **Bounded concurrency:** semaphores provide bounded concurrency, but a worker pool also allows even more bounds for the number of goroutines created
- **Backpressure:** when the jobs channel fills, the producer blocks until a worker consumes an url and frees up space
- **Deadlocks:** I had a few deadlocks when managing the jobs and results channel as job submission in main was not placed in a goroutine, so main would be waiting to place a new job on a worker while the workers waited to return the result to main 
- **Error handling:** in idiomatic go, functions typically return a result and an error; erros are handled at call site
- **Resource management:** `defer` schedules function execution before the surrounding function returns

## Usage

Add URLs to `sites.txt` and run:

```
go run .
```

### Sample Output

```
URL: https://github.com | Status: 200 OK | Latency: 199.630334ms
URL: https://stripe.com | Status: 200 OK | Latency: 337.767243ms
URL: https://netflix.com | Status: | Latency: 5.001s | ERROR: context deadline exceeded
```

## Resources

- [Go by Example](https://gobyexample.com/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Standard Library](https://pkg.go.dev/std)