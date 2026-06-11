package main 
import "encoding/json"
import "fmt"

type User struct {
	FullName string `json:"Name"`
	Age int
}

func main() {
	var jsonString = `{"Name": "Fawwaz","Age":19}`
	var jsonData = []byte(jsonString)
	var data User 
	var err = json.Unmarshal(jsonData, &data)
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	fmt.Println("User :", data.FullName)
	fmt.Println("Age :", data.Age)
}