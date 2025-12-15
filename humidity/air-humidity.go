package humidity

import (
	coordinates2 "Concurrency2/coordinates"
	"context"
	"math/rand"
	"sync"
)

type StorageHumidity struct {
	mu     sync.Mutex
	sketch []map[coordinates2.Coordinates]float64
}

func (ws *StorageHumidity) appendixStorage(maps map[coordinates2.Coordinates]float64) {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	ws.sketch = append(ws.sketch, maps)
}

func RunHumiditySensors(wg *sync.WaitGroup, ctx context.Context, storage *StorageHumidity) {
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
				humidity := rand.Float64()
				dayDate[coordinates2.GenerateRandomCoordinates()] = humidity
				storage.appendixStorage(dayDate)
			}
		}()
	}
}
