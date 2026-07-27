dev:
	wgo run ./cmd/scaledown -v -timeout 5 -start "docker compose -f example/docker-compose.yml up helloworld -d" -stop "docker compose -f example/docker-compose.yml stop helloworld" -target :5555
