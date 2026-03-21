package main 

import (
	"fmt"
	"time"
)

func main() {
	ch := make(chan string)

	go func() {
		for range 3 {
			time.Sleep(1 * time.Second)
			ch <- "message"
		}
	}()

	for range 2 {
		select {
		case m := <-ch:
			fmt.Println(m)
		default:
			fmt.Println("no message recieved")
		}

		fmt.Println("processing..")
		time.Sleep(1500 * time.Millisecond)
	}
}
