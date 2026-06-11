package main

import (
	"errors"
	"fmt"
	"strings"

)

func validate(input string) (bool, error) {
	if strings.TrimSpace(input) == "" {
		return false, errors.New("Tidak boleh kosong")
	}

	return true, nil
}

func main() {
	var name string

	fmt.Print("Ketikan nama anda : ")
	fmt.Scanln(&name)

	if valid, err := validate(name); 
	valid {
		fmt.Println("Halo", name)
	} else {
		fmt.Println(err.Error())
	}
}
