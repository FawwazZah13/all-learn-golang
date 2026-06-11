package main

import (
	"encoding/json"
	"fmt"

)

type User struct {
	FullName string `json:"Name"`
	Age int
}


func main() {
	var object = []User{{"Fawwaz", 19}, {"Zahran", 20}}
	var jsonData, err = json.Marshal(object)

	if err != nil {
		fmt.Println(err.Error())
		return
	}

	var jsonString = string(jsonData)
	fmt.Println(jsonString)
}
