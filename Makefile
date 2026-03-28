.PHONY: build run convert clean

build:
	go build -o nu-pogodi .

run: build
	./nu-pogodi

convert:
	go run cmd/convert/main.go

clean:
	rm -f nu-pogodi screenshot_*.png
