dev:
	go install github.com/bokwoon95/wgo@latest
	wgo run ./cmd/scaledown -v -timeout 5 -start "docker compose -f example/docker-compose.yml up -d" -stop "docker compose -f example/docker-compose.yml stop" -target :5555

build:
	go build -ldflags "-w -s" ./cmd/scaledown

lint:
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.12.2
	golangci-lint fmt
	golangci-lint run

test:
	go test ./internal/service/...

test-race:
	go test -race -v -count=1 ./internal/service/...