package pressur

import (
	coordinates2 "Concurrency2/coordinates"
	"context"
	"math/rand"
	"sync"
)

type StoragePressur struct {
	mu     sync.Mutex
	sketch []map[coordinates2.Coordinates]float64
}

func (ws *StoragePressur) appendixStorage(maps map[coordinates2.Coordinates]float64) {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	ws.sketch = append(ws.sketch, maps)
}

func RunPressurSensors(wg *sync.WaitGroup, ctx context.Context, storage *StoragePressur) {
	sensors := rand.Intn(9) + 1
	for i := 0; i < sensors; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case <-ctx.Done():
				return
			default:
				dayDate := make(map[coordinates2.Coordinates]float64)
				pressure := rand.Float64() * 10
				dayDate[coordinates2.GenerateRandomCoordinates()] = pressure
				storage.appendixStorage(dayDate)
			}
		}()
	}
}
