package main

import (
	"fmt"
	"net"
	//"net/http"
)

func main() {
	fmt.Print("http_server port:")
	var port string 
	fmt.Scan(&port)
	http_server(port)
	
}

func http_server(port string){
	net.Listen("tcp",port)
}
func get(){}
func post(){}