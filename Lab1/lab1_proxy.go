package main

import (
	"bufio"
	"bytes"
	"io"
	"log"
	"net"
	"net/http"
)

func initiate(proxyPort string) {
	proxy(proxyPort)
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

		}
		go proxy_handler(conn, client)
	}
}

func proxy_handler(conn net.Conn, client *http.Client) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	req, err := http.ReadRequest(reader)
	if err != nil {
		log.Fatal(err)
	}
	resp, err := send_request(req, client)
	if err != nil {
	}

	send_response(resp, conn)
	//error(501)
}
func send_request(req *http.Request, client *http.Client) (*http.Response, error) {
	clientReq := req.Clone(req.Context())
	clientReq.RequestURI = ""
	if req.Method == "POST" && req.Body != nil {
		body, err := io.ReadAll(req.Body)
		if err != nil {

		}
		err = req.Body.Close()
		if err != nil {
			return nil, err
		}
		clientReq.Body = io.NopCloser(bytes.NewReader(body))
	}

	return client.Do(clientReq)
}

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
