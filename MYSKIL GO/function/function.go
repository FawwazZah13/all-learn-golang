package main

import "fmt"
// import "strings"

// import "fmt"
// import "strings"

// func main() {
// 	var name = []string{"Fawwaz","Zahran"}
// 	 message("Halo", name)
// }

// func  message(message string, arr[] string){
// 	var nameString = strings.Join(arr, " ")
// 	fmt.Println(message, nameString)
// }

// func main() {
// 	area, circum := calculate(10.8)
// 	fmt.Println(area, circum)
// }

// func calculate(d float64) (float64, float64) {
// 	var area = math.Pi * math.Pow(d/2, 2)
// 	var Circumference = math.Pi * d

// 	return area, Circumference
// }


// func main() {
// 	var avg = calculate(2,2,2,2,2,2,2)
// 	var msg = fmt.Sprintf("Rata-rata : %.2f", avg)

// 	fmt.Println(msg)
// }

// func calculate(numbers ...int) float64 {
// 	var total int = 0
// 	for _, number := range numbers {
// 		total += number
// 	}

// 	var avg = float64(total)/ float64(len(numbers))

// 	return avg
// }

// func main() {
// 	var getMinMax = func(n []int) (int, int) {
// 		var min, max int 
// 		for i, e := range n {
// 			switch {
// 			case i == 0:
// 				max, min = e, e
// 			case e > max:
// 				max = e
// 			case e < min:
// 				min = e
// 			}
// 		}
// 		return min, max
// 	}

// 	var numbers = []int{2,3,10,22}
// 	var min, max = getMinMax(numbers)

// 	 fmt.Println(min)
// 	fmt.Println(max)
// }

func main(){
	var hasil = filter([]string{"ini", "data"}, func(each string) bool {
		return true
	})
	fmt.Println(hasil)
}

func filter(data []string, callback func(string) bool) []string {
	var result []string
	for _, each := range data {
		if filtered := callback(each); filtered {
			result =  append(result, each)
		}
	}
	return result
}
