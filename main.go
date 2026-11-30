package main

import (
	"final-exam-go/processus"
	"final-exam-go/queue"
	"fmt"
)

func main() {
	fmt.Println("Hello, World!")

	processus.FirstProcessus()
	processus.SecondProcessus()
	processus.ThirdProcessus()

	queue.Queue()
}
