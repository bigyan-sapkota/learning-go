package main

import (
	"fmt"
	"sync"
)

func main(){
	fmt.Println("Channels in go")

	myCh := make(chan int, 2)
	wg := &sync.WaitGroup{}

	// myCh <- 5
	// fmt.Println(<- myCh)

	wg.Add(2)

	go func (ch <-chan int, wg *sync.WaitGroup){
		val, isChannelOpen := <-myCh;
		// fmt.Println(<- myCh)
		// fmt.Println(<- myCh)
		fmt.Println(isChannelOpen)
		fmt.Println(val)
		wg.Done()
	}(myCh, wg)

	go func (ch chan<- int, wg *sync.WaitGroup){
		myCh <- 0;
		// myCh <- 6;
		close(myCh)
		wg.Done()
	}(myCh, wg)

	wg.Wait()
}