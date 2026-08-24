.PHONY: bench test lint clean

bench: ## full shape matrix + per-topology transport floors, raw output in results/
	./scripts/run.sh

test:
	go test ./...

lint:
	golangci-lint run

clean:
	docker compose down -v
