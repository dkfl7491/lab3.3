.PHONY: check lint sanitize frameworks testify coverage-frameworks coverage-modes go-coverage
check: go-coverage coverage-modes
coverage-frameworks:
	$(MAKE) -C cpp coverage-frameworks
	$(MAKE) go-coverage
go-coverage:
	cd go && go test -count=1 ./... -coverprofile=coverage.out && go tool cover -html=coverage.out -o coverage.html && python3 coverage_check.py coverage.out --html coverage-summary.html
	cd go && go test -count=1 -tags testify ./... -coverprofile=coverage-all.out && go tool cover -html=coverage-all.out -o coverage-all.html && python3 coverage_check.py coverage-all.out --html coverage-all-summary.html
coverage-modes:
	$(MAKE) -C cpp coverage-modes
	cd go && set -e; for mode in linear double; do \
	 go test -count=1 -run "^TestProbingMode$$/^$$mode$$" -coverprofile=coverage-$$mode.out ./ds; python3 coverage_check.py coverage-$$mode.out --only open.go --html coverage-$$mode.html; \
	 go test -count=1 -tags testify -run "^(TestProbingMode|TestTestifyProbingMode)$$/^$$mode$$" -coverprofile=coverage-all-$$mode.out ./ds; python3 coverage_check.py coverage-all-$$mode.out --only open.go --html coverage-all-$$mode.html; \
	done
lint:
	$(MAKE) -C cpp lint
	cd go && golangci-lint run ./... && golangci-lint run --build-tags testify ./... && go vet ./...
sanitize:
	$(MAKE) -C cpp sanitize
frameworks:
	$(MAKE) -C cpp frameworks
	$(MAKE) testify
testify:
	cd go && go test -tags testify ./...
