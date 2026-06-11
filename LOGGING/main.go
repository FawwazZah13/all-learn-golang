package main

import (
	"fmt"
	"net"
	"os"

)

const (
	SERVER_HOST = "localhost"
	SERVER_PORT = "9988"
	SERVER_TYPE = "tcp"
)

func main() {
	fmt.Println("Serve running...")
	server, err := net.Listen(SERVER_TYPE, SERVER_HOST+":"+SERVER_PORT)
	if err != nil {
		fmt.Println("Error Listening...")
		os.Exit(1)
	}
	defer server.Close()
	fmt.Println("Listening on ", SERVER_HOST+":"+SERVER_PORT)
	fmt.Println("Waiting for client")

	for {
		connection, err := server.Accept()
		if err != nil {
			fmt.Println("Error accepted...")
			os.Exit(1)
		}
		go prosesClient(connection)
	}
}                  

func prosesClient(connection net.Conn) {
	buffer := make([]byte, 1024)
	mLen, err := connection.Read(buffer)
	if err != nil {
		fmt.Println("Error read...")
	}

	fmt.Println("Received: ", string(buffer[:mLen]))

	_,err = connection.Write([]byte("Terima kasih sudah mengirim pesan : "+string(buffer)))
	defer connection.Close()
}

// func init() {
// 	log.SetFormatter(&log.JSONFormatter{})
// }

// func main() {
// 	log.Info("Hello World")

// 	log.WithFields(log.Fields{
// 		"HEWAN" : "SINGA",
// 		"SIZE" : 100,
// 	}).Warn("TENTANG HEWAN")

// 	contextLogger := log.WithFields(log.Fields{
// 		"message" : "Data harus terus dibawa",
// 	})

// 	contextLogger.Debug("result 1")
// 	contextLogger.Info("result 2")
// 	contextLogger.WithFields(log.Fields{
// 		"data" : "response",
// 	}).Info("result 3")
// }
