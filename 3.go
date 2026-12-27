package main

import (
	"fmt"
	"sync"
	"time"
)

const N = 5
const MEALS = 3

var forks [N]sync.Mutex
var coutMutex sync.Mutex
var eaten [N]int

func printMessage(id int, message string) {
	coutMutex.Lock()
	fmt.Printf("Философ %d %s\n", id+1, message)
	coutMutex.Unlock()
}

func pause(id, meal int) {
	ms := 100 + (id*41+meal*67)%200
	time.Sleep(time.Duration(ms) * time.Millisecond)
}

func philosopher(id int, wg *sync.WaitGroup) {
	defer wg.Done()

	left := id
	right := (id + 1) % N
	first := left
	second := right

	if first > second {
		first, second = second, first
	}

	for i := 0; i < MEALS; i++ {
		printMessage(id, "размышляет")
		pause(id, i)

		printMessage(id, "проголодался")

		forks[first].Lock()
		printMessage(id, fmt.Sprintf("взял вилку %d", first+1))

		forks[second].Lock()
		printMessage(id, fmt.Sprintf("взял вилку %d", second+1))

		printMessage(id, fmt.Sprintf("ест (раз: %d)", i+1))
		pause(id, i+1)
		eaten[id]++

		forks[second].Unlock()
		forks[first].Unlock()
		printMessage(id, "положил вилки")
	}

	printMessage(id, "наелся и ушел")
}

func main() {
	var wg sync.WaitGroup

	for i := 0; i < N; i++ {
		wg.Add(1)
		go philosopher(i, &wg)
	}

	wg.Wait()

	fmt.Println("\nИтог:")
	for i := 0; i < N; i++ {
		fmt.Printf("Философ %d поел %d раз\n", i+1, eaten[i])
	}
}
