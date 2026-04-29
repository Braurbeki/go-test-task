.PHONY: test
test:
	go test ./tests/ -v -race -timeout 60s