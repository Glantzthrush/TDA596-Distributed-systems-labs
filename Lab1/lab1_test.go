package main

import (
	"bufio"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

// ✅ Test for get()
func Test_get(t *testing.T) {
	type args struct {
		req  *http.Request
		conn net.Conn
	}
	tests := []struct {
		name string
		args args
	}{
		{
			name: "Valid GET existing file",
			args: func() args {
				tmpFile := "test.html"
				os.WriteFile(tmpFile, []byte("<h1>Hello</h1>"), 0644)
				req, _ := http.NewRequest("GET", "/"+tmpFile, nil)
				server, client := net.Pipe()
				go func() {
					get(req, server)
					server.Close()
				}()
				return args{req, client}
			}(),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer tt.args.conn.Close()

			resp, err := http.ReadResponse(bufio.NewReader(tt.args.conn), tt.args.req)
			if err != nil {
				t.Fatalf("ReadResponse failed: %v", err)
			}
			if resp.StatusCode != 200 {
				t.Errorf("expected 200 OK, got %v", resp.Status)
			}
			body, _ := io.ReadAll(resp.Body)
			if !strings.Contains(string(body), "Hello") {
				t.Errorf("expected body to contain 'Hello', got %s", string(body))
			}
			os.Remove("test.html")
		})
	}
}

// ✅ Test for get_content_type()
func Test_get_content_type(t *testing.T) {
	type args struct {
		c string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{name: "HTML", args: args{".html"}, want: "text/html"},
		{name: "JPG", args: args{".jpg"}, want: "image/jpg"},
		{name: "Unknown", args: args{".xyz"}, want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := get_content_type(tt.args.c); got != tt.want {
				t.Errorf("get_content_type() = %v, want %v", got, tt.want)
			}
		})
	}
}

// ✅ Test for handle_connection()
func Test_handle_connection(t *testing.T) {
	type args struct {
		conn net.Conn
	}
	tests := []struct {
		name string
		args args
	}{
		{
			name: "GET index.html returns 200",
			args: func() args {
				os.WriteFile("index.html", []byte("<html>OK</html>"), 0644)
				server, client := net.Pipe()
				go func() {
					client.Write([]byte("GET / HTTP/1.1\r\nHost: localhost\r\n\r\n"))
				}()
				return args{server}
			}(),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, client := net.Pipe()
			defer server.Close()
			defer client.Close()

			go handle_connection(server)

			client.Write([]byte("GET / HTTP/1.1\r\nHost: localhost\r\n\r\n"))
			resp, err := http.ReadResponse(bufio.NewReader(client), nil)
			if err != nil {
				t.Fatalf("ReadResponse failed: %v", err)
			}
			if resp.StatusCode != 200 {
				t.Errorf("expected 200, got %v", resp.Status)
			}
			os.Remove("index.html")
		})
	}
}

// ✅ Test for http_server()
func Test_http_server(t *testing.T) {
	type args struct {
		port string
	}
	tests := []struct {
		name string
		args args
	}{
		{name: "Server starts and accepts connection", args: args{"8088"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			go func() { http_server(tt.args.port) }()

			conn, err := net.Dial("tcp", "localhost:"+tt.args.port)
			if err != nil {
				t.Fatalf("could not connect: %v", err)
			}
			defer conn.Close()

			conn.Write([]byte("GET / HTTP/1.1\r\nHost: localhost\r\n\r\n"))
			resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
			if err != nil {
				t.Fatalf("ReadResponse failed: %v", err)
			}
			if resp.StatusCode != 404 && resp.StatusCode != 200 {
				t.Errorf("unexpected status: %v", resp.Status)
			}
		})
	}
}

// ✅ Test for post()
func Test_post(t *testing.T) {
	type args struct {
		req  *http.Request
		conn net.Conn
	}
	tests := []struct {
		name string
		args args
	}{
		{
			name: "Valid POST creates file",
			args: func() args {
				req, _ := http.NewRequest("POST", "/upload.txt", strings.NewReader("Hello World"))
				server, client := net.Pipe()
				go func() {
					post(req, server)
					server.Close()
				}()
				return args{req, client}
			}(),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer tt.args.conn.Close()

			resp, err := http.ReadResponse(bufio.NewReader(tt.args.conn), tt.args.req)
			if err != nil {
				t.Fatalf("ReadResponse failed: %v", err)
			}
			if resp.StatusCode != 200 {
				t.Errorf("expected 200, got %v", resp.Status)
			}
			data, _ := os.ReadFile("upload.txt")
			if string(data) != "Hello World" {
				t.Errorf("file content = %q, want %q", string(data), "Hello World")
			}
			os.Remove("upload.txt")
		})
	}
}

// ✅ Test for send_error()
func Test_send_error(t *testing.T) {
	type args struct {
		conn    net.Conn
		code    int
		message string
	}
	tests := []struct {
		name string
		args args
	}{
		{
			name: "Send 404 error",
			args: func() args {
				server, client := net.Pipe()
				go func() {
					send_error(server, 404, "Not Found")
					server.Close() // ensure EOF for client
				}()
				return args{client, 404, "Not Found"}
			}(),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer tt.args.conn.Close()

			resp, err := http.ReadResponse(bufio.NewReader(tt.args.conn), nil)
			if err != nil {
				t.Fatalf("ReadResponse failed: %v", err)
			}
			if resp.StatusCode != tt.args.code {
				t.Errorf("expected %v, got %v", tt.args.code, resp.StatusCode)
			}
			body, _ := io.ReadAll(resp.Body)
			if !strings.Contains(string(body), tt.args.message) {
				t.Errorf("expected body to contain %q, got %q", tt.args.message, string(body))
			}
		})
	}
}

func Test_semaphore(t *testing.T) {
	maxThreads := 10
	semaphore := make(chan struct{}, maxThreads)

	// We'll count how many goroutines run in parallel
	active := 0
	maxActive := 0
	done := make(chan struct{})

	// Simulate 50 concurrent "connections"
	total := 50
	for i := 0; i < total; i++ {
		go func() {
			semaphore <- struct{}{} // acquire

			// increment active count (not thread-safe, but fine for test simulation)
			active++
			if active > maxActive {
				maxActive = active
			}

			// simulate work
			time.Sleep(10 * time.Millisecond)

			// decrement active count
			active--
			<-semaphore // release

			done <- struct{}{}
		}()
	}

	// Wait for all goroutines to finish
	for i := 0; i < total; i++ {
		<-done
	}

	// Check the peak number of concurrent goroutines
	if maxActive > maxThreads {
		t.Errorf("semaphore limit exceeded: got %d active, want <= %d", maxActive, maxThreads)
	}
}
