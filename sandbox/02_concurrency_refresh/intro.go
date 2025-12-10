package main

import (
	"fmt"
	"sync"
	"time"
)

func main_old() {
	wg := sync.WaitGroup{}
	wg.Add(2) // declare, that 2 goroutines participate

	go say("Hello", &wg)
	go say("world", &wg)

	a := 5
	increment(&a)
	increment(&a)
	increment(&a)
	increment(&a)
	fmt.Printf("New value of a=%v\n", a)

	// address
	a_addr := &a
	fmt.Println(a_addr)
	fmt.Println(*a_addr)
	*a_addr = 15
	fmt.Println(a_addr)
	fmt.Println(*a_addr)
	fmt.Println(a)

	fmt.Println("Working with arrs:")
	nums := []int{2, 3, 4, 5, 6, 777}
	double(&nums)
	fmt.Println(nums)

	wg.Wait() // wait, to avoid termiantion
}

func say(s string, wg *sync.WaitGroup) { // send ref to interact with Waitgroup
	defer wg.Done() // delays exec until the surrounding function returns, useful for cleanup: closing files,m unlockig mutexes
	for i := 1; i < 5; i++ {
		time.Sleep(500 * time.Millisecond)
		fmt.Println(s)
	}
}

func increment(n *int) { // pointer (stires mem address)
	*n = *n + 1 // dereference a pointer to access the val
}

func double(arr *[]int) {
	for i := range *arr {
		(*arr)[i] *= 2
	}
}
