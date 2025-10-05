.PHONY: install test-lru test-ssml test

install:
	go mod download

test-lru:
	gotestsum --format testname ./src/lru

test-ssml:
	gotestsum --format testname ./src/ssml

test:
	gotestsum --format testname ./src/lru ./src/ssml