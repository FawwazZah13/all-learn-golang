package main

import "encoding/json"
import "fmt"

type User struct {
	FullName string `json:"Name"`
	Age int
}


func main() {
	var jsonString = `[
		{"Name": "Fawwaz", "Age": 19},
		{"Name": "Zahran", "Age": 18}
	]`

	var data []User
	var err = json.Unmarshal([]byte(jsonString), &data)
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	fmt.Println("user 1:", data[0].FullName)
	fmt.Println("user 2:", data[1].FullName)
}
