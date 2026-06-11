package main

import "fmt"
import "buku/lib"

func main() {
	xs := []float64{1,2,30,40,50}
	avg := math.Average(xs)
	fmt.Println(avg)
}