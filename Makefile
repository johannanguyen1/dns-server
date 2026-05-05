all: build
build: 
# 	go build -o dns_server johanna/server/server.go
	go build -o dns_server cmd/main.go

clean:
	rm -fv dns_server