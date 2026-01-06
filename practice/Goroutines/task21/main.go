package main

import "Gopher-sandbox/practice/Goroutines/task21/worker"

func main() {
	storage := make(map[string]string)
	worker.WorkerPool(storage)
}
