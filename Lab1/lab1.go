package main

import (
	"fmt"
	"net"
	"net/http"
	"runtime"
)

func main() {
	fmt.Print("http_server port:")
	var port string
	fmt.Scan(&port)
	http_server(port)

}

func http_server(port string) {
	maxThreads := 10
	semaphore := make(chan struct{}, maxThreads)
	listen, err := net.Listen("tcp", port)
	if err != nil {
		return
	}
	for {
		connection, error := listen.Accept()
		if error != nil {
		}
		go func(conn net.Conn) {
			semaphore <- struct{}{}
			handle_connection(connection)
			defer func() { <-semaphore }()
		}(connection)
	}
	//TODO wait for a goroutine to finish add channel
}

func handle_connection(conn net.Conn) {
	data, error := conn.Read(make([]byte, 2048))
	if error != nil {
	}

}
func get()  {}
func post() {}

//501 404 400
