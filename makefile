APP_NAME := tnote

.SILENT:
.PHONY: build run clean

build:
	go build -o $(APP_NAME) ./cmd/tnote

run: build
	./$(APP_NAME)

clean:
	rm -f $(APP_NAME)
