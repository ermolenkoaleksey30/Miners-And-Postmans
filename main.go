package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func main() {
	coalChan := make(chan int)
	postChan := make(chan string)

	var totalCoal int
	var totalPost []string

	minerwg := &sync.WaitGroup{}
	totalcoalwg := &sync.WaitGroup{}

	postwg := &sync.WaitGroup{}
	totalpostwg := &sync.WaitGroup{}

	parentContext, parentContextCancel := context.WithCancel(context.Background())
	childrenContext, childrenContextCancel := context.WithCancel(parentContext)

	minerwg.Add(1)
	go miner(parentContext, minerwg, coalChan, 10)
	minerwg.Add(1)
	go miner(parentContext, minerwg, coalChan, 20)
	minerwg.Add(1)
	go miner(parentContext, minerwg, coalChan, 30)
	totalcoalwg.Add(1)
	go totcoal(totalcoalwg, &totalCoal, coalChan)

	postwg.Add(1)
	go postman(childrenContext, postwg, postChan, "Hello")
	postwg.Add(1)
	go postman(childrenContext, postwg, postChan, "HowAreYou?")
	postwg.Add(1)
	go postman(childrenContext, postwg, postChan, "Bay")
	totalpostwg.Add(1)
	go totalpost(totalpostwg, &totalPost, postChan)

	time.Sleep(5 * time.Second)

	parentContextCancel()
	childrenContextCancel()

	minerwg.Wait()
	postwg.Wait()

	close(coalChan)
	close(postChan)

	totalcoalwg.Wait()
	totalpostwg.Wait()

	time.Sleep(2 * time.Second)

	fmt.Println(totalPost)
	fmt.Println(totalCoal)
}
