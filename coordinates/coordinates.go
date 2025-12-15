package coordinates

import (
	"math/rand/v2"
)

type Coordinates struct {
	Lat float64
	Lon float64
}

func GenerateRandomCoordinates() Coordinates {
	return Coordinates{
		// Формула: min + rand * (max - min)
		Lat: -90 + rand.Float64()*(90-(-90)),    // диапазон [-90, 90]
		Lon: -180 + rand.Float64()*(180-(-180)), // диапазон [-180, 180]
	}
}
