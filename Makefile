ORDER_LOG_COLOR ?= 1

.PHONY: run test test-race vet check-js check

run:
	ORDER_LOG_COLOR="$(ORDER_LOG_COLOR)" air

test:
	go test ./...

test-race:
	go test -race ./...

vet:
	go vet ./...

check-js:
	node --check web/app.js

check: test-race vet check-js
