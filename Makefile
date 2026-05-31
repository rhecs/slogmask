.PHONY: test vet bench check

test:
	go test ./...

vet:
	go vet ./...

bench:
	go test -bench=. ./...

check: test vet
