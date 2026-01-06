package worker

import (
	"fmt"
	"strconv"
	"sync"
)

func WorkerPool(s map[string]string) {
	wg := &sync.WaitGroup{}
	mtx := &sync.RWMutex{}
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go AddToStorage(mtx, wg, s, strconv.Itoa(i), strconv.Itoa(i+1))
		wg.Add(1)
		go ReadStorage(wg, mtx, s)
	}
	wg.Wait()
	fmt.Println("done")
}
func ReadStorage(wg *sync.WaitGroup, Rwmtx *sync.RWMutex, s map[string]string) {
	defer wg.Done()
	fmt.Println("Я горутина,я начала чтение!")
	Rwmtx.RLock()
	for k, v := range s {
		fmt.Println(k, v)
	}
	Rwmtx.RUnlock()

}
func AddToStorage(mtx *sync.RWMutex, wg *sync.WaitGroup, s map[string]string, key string, value string) {
	defer wg.Done()
	fmt.Println("Я горутина,я начала запись!")
	mtx.Lock()
	s[key] = value
	mtx.Unlock()

}
