package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"
)

var i atomic.Uint64

type SensorData struct {
	SensorType string
	Value      float64
	Timing     time.Time
	Coords     string
}

func main() {
	defer fmt.Println("Main goroutine finished")
	AirPressureContext, AirPressureCancel := context.WithCancel(context.Background())
	AirMoistureContext, AirMoistureCancel := context.WithCancel(context.Background())
	SeismicActivityContext, SeismicActivityCancel := context.WithCancel(context.Background())
	wg := &sync.WaitGroup{}
	Ch := make(chan SensorData)
	go func() {
		defer close(Ch)
		for i := 0; i < 10; i++ {
			wg.Add(1)
			go RunSensor(wg, AirPressureContext, "AirPressure", Ch)
			wg.Add(1)
			go RunSensor(wg, AirMoistureContext, "AirMoisture", Ch)
			wg.Add(1)
			go RunSensor(wg, SeismicActivityContext, "SeismicActivity", Ch)
		}
		wg.Wait()
	}()
	go func() {
		defer fmt.Println("All goroutines killed")
		time.Sleep(2 * time.Second)
		AirPressureCancel()
		time.Sleep(2 * time.Second)
		AirMoistureCancel()
		time.Sleep(2 * time.Second)
		SeismicActivityCancel()
	}()
	for v := range Ch {
		fmt.Println(v)
	}
}
func RunSensor(wg *sync.WaitGroup, ctx context.Context, SType string, ch chan<- SensorData) {
	defer wg.Done()
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	val := 0
	for {
		select {
		case <-ctx.Done():
			i.Add(1)
			val = int(i.Load())
			fmt.Println(SType, val, " Done")
			return
		case <-ticker.C:
			value := rand.Float64()
			coords := fmt.Sprintf("x:%.2f y:%.2f", rand.Float64(), rand.Float64())
			select {
			case <-ctx.Done():
				i.Add(1)
				val = int(i.Load())
				fmt.Println(SType, val, " Done")
				return
			case ch <- SensorData{
				SensorType: SType,
				Value:      value,
				Timing:     time.Now(),
				Coords:     coords,
			}:
			}

		}

	}
}
