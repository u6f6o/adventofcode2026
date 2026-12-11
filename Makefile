.PHONY: new run test test-all

new:   ## make new D=4   scaffold day 4
	@go run ./tools/new $(D)

run:   ## make run D=4 [P=2]
	@go run . $(D) $(P)

test:  ## make test D=4
	@go test -v ./days/day$(shell printf '%02d' $(D))

test-all:
	@go test ./...
