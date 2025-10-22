build:
	go build -o cmd/rsshub/rsshub ./cmd/rsshub

fmt:
	gofumpt -w -l .
