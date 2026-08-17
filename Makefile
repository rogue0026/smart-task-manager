.PHONY: build
build:
	go build -o ./cmd/build/smart-task-manager ./cmd/app/main.go

.PHONY: run
run: build
	./cmd/build/smart-task-manager