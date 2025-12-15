package main

import (
	coordinates2 "Concurrency2/coordinates"
	"fmt"
)

func readStorage(types []map[coordinates2.Coordinates]float64) {
	for v, dayMap := range types {
		fmt.Printf("В день %v  : %v\n", v, "")
		for coord, value := range dayMap {
			fmt.Printf("значение было : %v  , по кординатам : %4.f\n ", coord, value)
		}
	}
}
func main() {

}
