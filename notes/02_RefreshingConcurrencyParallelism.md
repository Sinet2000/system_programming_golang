# Refreshing Concurrency and Parallelism
- Understanding goroutines
- Managing data races
- Making sense of channels
- The guarantee of delivery
- State and signaling

## Understanding goroutines
> Goroutines are functions created and scheduled to be run independently by the Go scheduler. The Go scheduler is responsible for the maangement and execution of goroutines. 

## Chaning shared state
> Imagine a scenario where two diligent workers are tasked with packing items into boxes in a busy
warehouse. Each worker fills a fixed number of things into packets, and we must keep track of the
total number of items packed. This seemingly straightforward task, analogous to concurrent programming, can quickly become a
nightmare when not handled properly. With proper synchronization, the workers may avoid intentionally
interfering with each other’s work, leading to incorrect results and unpredictable behavior. It’s a classic
example of a data race, a common challenge in concurrent programming.

## Mutexes
