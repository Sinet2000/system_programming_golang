# Why Go?
[System Programming Essentials with Go](https://github.com/PacktPublishing/System-Programming-Essentials-with-Go/tree/main)

- Concurrency and goroutines
- Interacting with the OS
- Tooling
- Cross-platform dev with Go

> There are many lanauges that claim the title of "C/C++ killer" with their pleges of impressive performance, but we can fall into hidden traps such as a steep learning curve, high cognitive laod, a lack of community and support, inconsistent APIs with constant breaing changes, and a lack of adoption!

> Go design philosophy: simplicity, expressivenes, robustness, and efficiency. 

> Go is criticised for GC, specifically for pauses and explicit memory limits, but if ou still have this pet peeve with Go, don't worry. From Go 1.2 and above it has more granular memory management.

> Note: GC worst-case scenario, the stop-the-world time is typically less than 100 microseconds

## Concurrency
1. Real-time sys demand precision, miliseconds matter
2. Concurrency increases throughput (how many units of information a system can process in a given amount of time)
3. Concurrency isolation abilities guarantee data integrity by preventing interference

## Goroutines
> Go conc. model relies on goroutines and channels

- **Goroutines**: lightweight execution threads, often referred to as green threads. Creating them is cost-effective, unlike conventional threads, they exhibit remarkable efficiency, enabling thousands of goroutines to run simultaneously on just a free OS threads
- **Channels**: mechanism for goroutines to commincate and synchronize without resorting to locks, inspired by [Communicating Sequantial Process](https://www.cs.cmu.edu/~crary/819-f09/Hoare78.pdf), emphasizing coordinated interactions between concurrent components.

> "Dont communicate by sharing memory, share memory by communicating" - “Share by communicating, not
by locking” 

### Note. Callback Hell
Callback hell, also known as the “pyramid of doom,” is a term used in programming to describe
a situation where nested and interdependent callback functions make the code difficult to read,
understand, and maintain. This typically occurs in asynchronous programming environments,
such as JavaScript, where callbacks are used to handle asynchronous operations.
```js
// Example of "callback hell" — the classic pyramid of doom
getUser(id, function (user) {
  getOrders(user, function (orders) {
    getOrderDetails(orders[0], function (details) {
      processDetails(details, function (result) {
        console.log("Done:", result);
      });
    });
  });
});
```

## Interacting with the OS
Go’s approach to system calls is designed to be safe and efficient, especially in the context of its
concurrency model.

## Tooling
| Command        | Meaning                               | Example                     |
|----------------|----------------------------------------|------------------------------|
| `go build`     | Compile the code into a binary         | `go build ./cmd/api`         |
| `go run`       | Compile + run a Go program             | `go run main.go`             |
| `go test`      | Run tests in the current module        | `go test ./...`              |
| `go fmt`       | Format Go source files                 | `go fmt ./...`               |
| `go mod init`  | Initialize a new Go module             | `go mod init example.com/x`  |
| `go mod tidy`  | Clean up + add/remove module deps      | `go mod tidy`                |
| `go get`       | Add/update a dependency module         | `go get github.com/foo/bar`  |
| `go install`   | Install a binary to `$GOBIN`           | `go install cmd/tool@latest` |
| `go vet`       | Check code for potential errors or suspicious constructs| |

## cross platform
1. Compile for Linux: use GOOS env to linux and GOARCH env for amd64
`GOOS=linux GOARCH=amd64 go build`
2. macOS:
`GOOS=darwin GOARCH=amd64 go run`
3. Assume have files: main_win.go and main_linux.go and want to use build tags to ensure code segmentation: 
```golang
// go:build windows
package main

import "fmt"

func main() {
	fmt.Println("This is Windows!")
}
```

```golang
// go:build linux
package main

import "fmt"

func main() {
	fmt.Println("This is Linux!")
}

```

These are the commands to use to compile these programs, respectively:
- `GOOS=windows go build -o app.exe`
- `GOOS=linux go build -o app`