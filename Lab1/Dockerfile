FROM golang:1.25 AS builder
ARG CGO_ENABLED=0
WORKDIR /app

COPY go.mod ./
RUN go mod download
COPY . .

RUN go build -o server

FROM scratch
COPY --from=builder /app/server .


EXPOSE 7070 7077
ENTRYPOINT ["/server"]
#CMD proxy ["7070"]
#CMD http ["7077"]