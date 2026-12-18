.PHONY: build test

build:
	go build -buildvcs=false -o excad .

test:
	go test -buildvcs=false ./...
