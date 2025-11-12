package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"net/http"
)

func main() {
	fmt.Print("proxy_server port:")
	var port string
	fmt.Scan(&port)
	proxy(port)
}
func proxy(port string) {
	var client = &http.Client{}
	listen, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return
	}
	for {
		conn, err := listen.Accept()
		if err != nil {

			proxy_handler(conn, client)
		}
	}
}

func proxy_handler(conn net.Conn, client *http.Client) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	req, err := http.ReadRequest(reader)
	if err != nil {
		log.Fatal(err)
	}
	//error(501)
}
func send_request() {

}

func send_response() {

}
