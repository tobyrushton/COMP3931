COVERAGE_THRESHOLD := 60

.PHONY: test-coverage
test-coverage:
	go test ./... -coverprofile=cover.out -coverpkg=./pkg/...
	@COVERAGE=$$(go tool cover -func=cover.out | tail -1 | awk '{print $$3}' | tr -d '%'); \
	if [ $$(echo "$$COVERAGE < $(COVERAGE_THRESHOLD)" | bc -l) -eq 1 ]; then \
		echo "FAIL: Coverage $$COVERAGE% is below threshold $(COVERAGE_THRESHOLD)%"; \
		exit 1; \
	fi