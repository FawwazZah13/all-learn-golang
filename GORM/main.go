package main

import (
	"fmt"
	"gorm/models"

	"github.com/jinzhu/gorm"
	_ "github.com/lib/pq"
)

var DB *gorm.DB

func main() {
	var err error
	DB, err = gorm.Open("postgres", "postgres://postgres:f13052007@127.0.0.1/postgres?sslmode=disable")

	if err != nil {
		panic("Gagal connect ke database")
	}

	defer DB.Close()

	fmt.Println("Sukses connect ke database")

	Migrate()
}

func Migrate() {
	DB.AutoMigrate(&models.Student{})

	data := models.Student{}
	if DB.Find(&data).RecordNotFound() {
		fmt.Print("======== run seeder user ========")
		seederUser()
	}
}

func seederUser() {
	data := models.Student{
		Student_id:       1,
		Student_name:     "Muhammad Fawwaz Zahran",
		Student_age:      20,
		Student_address:  "Bogor",
		Student_phone_no: "08123456789",
	}
	DB.Create(&data)
}
