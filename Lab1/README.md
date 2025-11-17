Lab1: HTTP Server and proxy in Go

Authors:
group 70

This projects implements:
A HTTP server with get and post
A Proxy server with get
Docker

How to run without Docker:


$ go run .

"http_server port:" 7070
"proxy_server port:" 7077

How to run with Docker

run -it --rm
docker run -it --rm -p 7070:7070 -p 7077:7077 lab1-server

"http_server port:" 7070
"proxy_server port:" 7077