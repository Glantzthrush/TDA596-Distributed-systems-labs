package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
)

// creates the proxy and starts listening for connections
func proxy(port string) {
	var client = &http.Client{}
	listen, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return
	}
	for {
		conn, err := listen.Accept()
		if err != nil {
			log.Println("listen.accept error", err)
		}
		go proxy_handler(conn, client)
	}
}

// reads from connection, checks requests, sends back response to client
func proxy_handler(conn net.Conn, client *http.Client) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	req, err := http.ReadRequest(reader)
	if err != nil {
		log.Println("failed to read request", err)
	}
	resp, err := send_request(req, client)
	if err != nil {
		log.Println("failed to read request", err)
	}
	send_response(resp, conn)

}

// Checks so that the request is a get and forwards it to the server
func send_request(req *http.Request, client *http.Client) (*http.Response, error) {
	clientReq := req.Clone(req.Context())
	clientReq.RequestURI = ""
	switch req.Method {
	case "GET":
		fmt.Println(clientReq.URL.String())
		return client.Get(clientReq.URL.String())
	default:
		return &http.Response{
			StatusCode: 501,
			Proto:      "HTTP/1.1",
			ProtoMajor: 1,
			ProtoMinor: 1,
			Header: http.Header{
				"Content-Type": []string{"text/plain"},
			},
			Body: io.NopCloser(strings.NewReader("Not Implemented\n")),
		}, nil
	}

}

// sends the response from the server to the client
func send_response(resp *http.Response, conn net.Conn) {
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {

		}
	}(resp.Body)
	err := resp.Write(conn)
	if err != nil {
		return
	}

}
