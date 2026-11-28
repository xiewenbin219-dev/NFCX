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
TOOLS := staticnested_2nt staticnested_1nt staticnested_0nt mfkey32 mfkey32v2 mfkey64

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
	@set -eu; \
	mfkeycheck() { \
	  tool="$$1"; want="$$2"; shift 2; \
	  out="$$( ./$(OUT)/$$tool $$* 2>&1 )"; \
	  printf '%s\n' "$$out" | grep -qi "Found Key: \[$$want\]" || { \
	    echo "$$tool verify failed for '$$*', expected $$want" >&2; \
	    echo "$$out" >&2; exit 1; }; \
	}; \
	mfkeycheck mfkey32 ffffffffffff 57DA41DA 01200145 7B70C62C 909121F2 F9206A8B 908B8981; \
	mfkeycheck mfkey32v2 a0a1a2a3a4a5 12345678 1AD8DF2B 1D316024 620EF048 30D6CB07 C52077E2 837AC61A; \
	mfkeycheck mfkey32v2 ffffffffffff 52B0F519 5417D1F8 4D545EA7 E15AC8C2 A1BA88C6 DAC1A7F4 5AE5C37F; \
	mfkeycheck mfkey64 ffffffffffff 9C599B32 82A4166C A1E458CE 6EEA41E0 5CADF439; \
	echo "mfkey verify: 4 upstream vectors recovered the expected keys"
	@set -eu; \
	tmp="$$( mktemp -d )"; trap 'rm -rf "$$tmp"' EXIT; \
	( cd "$$tmp" && "$(abspath $(OUT))/staticnested_1nt" a13e4902 15 d14191b3 2e9e49fc 1111 >/dev/null 2>&1 ); \
	dic="$$tmp/keys_a13e4902_15_d14191b3.dic"; \
	test -f "$$dic" || { echo "staticnested_1nt produced no dictionary" >&2; exit 1; }; \
	count="$$( grep -c . "$$dic" )"; \
	test "$$count" -gt 1000 || { echo "staticnested_1nt dictionary too small: $$count" >&2; exit 1; }; \
	echo "staticnested_1nt verify: $$count candidate keys from the documented trace"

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
