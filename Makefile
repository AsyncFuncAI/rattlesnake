# Rattlesnake build:
#   - `make` / `make fallback`: builds the explicitly separated UNVERIFIED Rust
#     fallback shared library (`build/librattlesnake_fallback.so`) by stripping
#     Rattle-only attributes and contract clauses from `core/src/lib.rt`.
#   - `make clean`: removes `build/`.

RUSTC ?= rustc
BUILD_DIR := build
STRIPPED_CORE := $(BUILD_DIR)/core_stripped.rs
FALLBACK_SO := $(BUILD_DIR)/librattlesnake_fallback.so

.PHONY: all fallback clean

all: fallback

fallback: $(FALLBACK_SO)

$(STRIPPED_CORE): core/src/lib.rt
	@mkdir -p $(BUILD_DIR)
	sed -E \
		-e '/^#!\[dialect\(Rust\)\]/d' \
		-e '/^#!\[targets\(/d' \
		-e '/^#\[total\]/d' \
		-e '/^[[:space:]]*(requires|ensures)[[:space:]]*\{/d' \
		core/src/lib.rt > $(STRIPPED_CORE)

$(FALLBACK_SO): fallback/bridge.rs $(STRIPPED_CORE)
	$(RUSTC) --edition 2021 --crate-type cdylib -O -o $(FALLBACK_SO) fallback/bridge.rs

clean:
	rm -rf $(BUILD_DIR)

.PHONY: review
review: $(STRIPPED_CORE)
	$(RUSTC) --edition 2021 --test review/check.rs -o build/review
	./build/review

.PHONY: test demo
test: fallback review
	go -C tests test -count=1 ./...

demo: fallback
	go -C tests run ./demo
