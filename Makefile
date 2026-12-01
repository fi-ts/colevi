.PHONY: lint
lint:
	golangci-lint run --timeout=5m --show-stats=false
