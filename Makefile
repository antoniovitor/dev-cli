.PHONY: build install test live live-domains fmt
build:
	./build.sh
install: build
	./install.sh
test:
	go test -mod=readonly -race ./...
live: build
	DEV_LIVE=1 go test -mod=readonly -count=1 -v -run '^TestLive$$' .
live-domains: build
	DEV_LIVE_DOMAINS=1 go test -mod=readonly -count=1 -v -run '^TestLiveDomains$$' .
fmt:
	gofmt -w *.go

.PHONY: test-core
test-core:
	go test -race ports.go launch.go project.go ports_test.go wrapper_test.go project_test.go inventory_test.go
