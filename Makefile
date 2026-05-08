run: #should have the db inizialized before
	go run ./cmd/api

test:
	go test ./...

race:
	go test -race -count=1 ./tests/integration/...

bench:
	go test -bench=BenchmarkMenuCacheHotPath -benchmem -run='^$$' ./tests/integration/...

vet:
	go vet ./...
