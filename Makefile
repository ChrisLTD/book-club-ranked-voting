.PHONY: build clean stop start restart test

build:
	go build -o bookclub-srv ./cmd/srv

clean:
	rm -f srv

test:
	go test ./...
