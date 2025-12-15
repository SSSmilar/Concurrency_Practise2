package main

import (
	"Concurrency2/coordinates"
	"fmt"
)

func main() {
	coords := coordinates.GenerateRandomCoordinates()
	fmt.Println(coords)
}
