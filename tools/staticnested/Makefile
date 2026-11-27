# Static-nested solvers, ported from Proxmark3's tools/mfc/card_only.
#
# These are offline key-recovery tools: they take captured nonce/keystream pairs
# and print candidate keys. They never touch a reader, so they build and run on
# any host without hardware.

CC ?= cc
CFLAGS ?= -O2 -w
LDLIBS ?= -lpthread

INCLUDES := -Iinclude -Iinclude/crapto1 -Isrc
OUT ?= out
# DEST is the NFCX runtime directory; leave empty to build in-tree only.
DEST ?=

SHARED_SRCS := src/nested_util.c src/crapto1.c src/crypto1.c src/bucketsort.c
TOOLS := staticnested_2nt staticnested_1nt staticnested_0nt

.PHONY: all verify clean install

all: $(addprefix $(OUT)/,$(TOOLS))

$(OUT):
	mkdir -p $(OUT)

$(OUT)/%: src/%.c $(SHARED_SRCS) | $(OUT)
	$(CC) $(CFLAGS) $(INCLUDES) -o $@ src/$*.c $(SHARED_SRCS) $(LDLIBS)

# Upstream's own vectors (tools/mfc/card_only/staticnested_2nt_test.sh). The
# recovered keys are FFFFFFFFFFFF01..03; a regression here means the vendored
# crapto1 or the shim broke.
verify: all
	@set -eu; \
	check() { \
	  out="$$( ./$(OUT)/staticnested_2nt 461dce03 7eef3586 $$1 322bc14d $$2 2>&1 )"; \
	  printf '%s\n' "$$out" | grep -qi "ffffffffff$$3" || { \
	    echo "staticnested verify failed for $$1/$$2, expected ffffffffff$$3" >&2; \
	    echo "$$out" >&2; exit 1; }; \
	}; \
	check ffb02eda ffc875ca 01; \
	check 7f21594f 7f815fba 02; \
	check ff315fe7 ffc1364d 03; \
	check d742a617 d7f2f337 04; \
	echo "staticnested verify: 4 vectors recovered the expected keys"

install: all
	@test -n "$(DEST)" || { echo "install requires DEST=<runtime dir>" >&2; exit 2; }
	mkdir -p "$(DEST)"
	@for tool in $(TOOLS); do \
	  install -m 0755 "$(OUT)/$$tool$(EXE_SUFFIX)" "$(DEST)/$$tool$(EXE_SUFFIX)"; \
	done
	install -m 0644 sources.lock "$(DEST)/staticnested-source.lock"
	install -m 0644 LICENSE "$(DEST)/LICENSES/staticnested-GPL-3.0-or-later.txt"

clean:
	rm -rf $(OUT)
