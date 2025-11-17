package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// sets port for proxy and server and initiates it
func main() {
	var proxyPort, port string

	fmt.Print("http_server port:")
	fmt.Scan(&port)

	fmt.Print("proxy_server port:")
	fmt.Scan(&proxyPort)

	go http_server(port) //runs http server in goroutine & proxy in parallel
	proxy(proxyPort)
}

// semaphore limits to 10 goroutines and waits for a goroutine to finish before
// starting a new goroutine if we already have 10 goroutines active
func http_server(port string) {
	maxThreads := 10

	semaphore := make(chan struct{}, maxThreads)
	listen, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("failed to start server")
	}
	for {
		conn, err := listen.Accept()
		if err != nil {
			log.Println("listen.accept error", err)
			continue
		}

		go func(conn net.Conn) {
			semaphore <- struct{}{}
			defer func() { <-semaphore }()
			handle_connection(conn)
		}(conn)
	}

}

// Reads from the connection and checks the requested method
func handle_connection(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	req, err := http.ReadRequest(reader)
	if err != nil {
		log.Println("failed to read request", err)
		return
	}

	switch req.Method {
	case "GET":
		get(req, conn)
	case "POST":
		post(req, conn)
	default:
		send_error(conn, 501, "not Implemented")
	}
}

// gets the requested file
func get(req *http.Request, conn net.Conn) {
	filePath := "." + req.URL.Path
	if filePath == "./" {
		filePath = "./index.html"
	}

	ext := strings.ToLower(filepath.Ext(filePath))
	contentType := get_content_type(ext)
	if contentType == "wrong type" {
		send_error(conn, 400, "Bad Request")
		return
	}

	file, err := os.Open(filePath)
	if err != nil {
		send_error(conn, 404, "Not Found")
		return
	}

	defer file.Close()

	response := &http.Response{
		StatusCode: 200,
		Proto:      "HTTP/1.1",
		ProtoMajor: 1,
		ProtoMinor: 1,
		Header:     make(http.Header),
		Body:       file,
	}
	info, _ := file.Stat()
	response.Header.Set("Content-Type", get_content_type(ext))
	response.Header.Set("Content-Length", fmt.Sprint(info.Size()))
	err = response.Write(conn)
	if err != nil {
		log.Println("failed to write response", err)
	}
}

// posts the sent file to the server
func post(req *http.Request, conn net.Conn) {

	filePath := "." + req.URL.Path

	ext := strings.ToLower(filepath.Ext(filePath))

	contentType := get_content_type(ext)
	if contentType == "wrong type" {
		send_error(conn, 400, "Bad Request")
		return
	}

	// Read body and store file
	body, err := io.ReadAll(req.Body)
	if err != nil {
		log.Fatal(err)
	}

	err = os.WriteFile(filePath, body, 0666)
	if err != nil {
		log.Println("failed to write file", err)
	}

	resp := &http.Response{
		StatusCode: 200,
		Proto:      "HTTP/1.1",
		ProtoMajor: 1,
		ProtoMinor: 1,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader("File stored successfully")),
	}
	resp.Header.Set("Content-Type", "text/plain")
	resp.Header.Set("Content-Length", fmt.Sprint(len("File stored successfully")))
	resp.Write(conn)
}

// checks if its one of the accepted types
func get_content_type(c string) string {
	switch c {
	case ".html":
		return "text/html"
	case ".txt":
		return "text/plain"
	case ".gif":
		return "image/gif"
	case ".jpeg":
		return "image/jpeg"
	case ".jpg":
		return "image/jpg"
	case ".css":
		return "text/css"
	default:
		return "wrong type"
	}
}

// creates error message adn sends it to the client
func send_error(conn net.Conn, code int, message string) {
	resp := &http.Response{
		StatusCode: code,
		Proto:      "HTTP/1.1",
		ProtoMajor: 1,
		ProtoMinor: 1,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(message + "\n")),
	}
	resp.Header.Set("Content-Type", "text/plain")
	err := resp.Write(conn)
	if err != nil {
		log.Println("failed to write message", err)
	}
}
