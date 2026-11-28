GO=go
BIN_PATH=./bin
TEST_PATH=./tests
SCRIPT=./scripts/main.go

.DEFAULT_GOAL=make
.PHONY: test, compile_test

test:
	@$(GO) run $(SCRIPT) test mycc | grep -E "^[^?]"

make: test
	@$(GO) run $(SCRIPT) build mycc

$(BIN_PATH)/mycc: test
	@$(GO) run $(SCRIPT) build mycc

compile_test: $(BIN_PATH)/mycc
	@(cp $(BIN_PATH)/mycc $(TEST_PATH))
	@(cd $(TEST_PATH) && ./test_all.sh)

