.PHONY: build clean

build:
	go build -o ./findport ./cmd/findport

clean:
	rm -f ./findport
