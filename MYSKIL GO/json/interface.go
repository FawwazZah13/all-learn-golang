package main

import "encoding/json"
import "fmt"

func main() {
	var jsonString = `{"Name": "Fawwaz","Age":19}`
	var jsonData = []byte(jsonString)

	var data1 map[string]interface{}
	json.Unmarshal(jsonData, &data1)
	fmt.Println("user :", data1["Name"])
	fmt.Println("age :", data1["Age"])

	var data2 map[string]interface{}
	json.Unmarshal(jsonData, &data2)
	fmt.Println("user :", data2["Name"])
	fmt.Println("age :", data2["Age"])
}
