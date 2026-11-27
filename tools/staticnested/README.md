# Static-nested key recovery tools

Offline MIFARE Classic **static / static-encrypted nonce** key recovery, ported
verbatim from the Proxmark3 project so NFCX can solve static-nonce cards without
a Proxmark.

## Why these tools

`mfoc` (nested), `mfcuk` (darkside) and `mfoc-hardnested` all fail on cards whose
nested nonce is static or static-encrypted (FM11RF08S-class), because they rely
on collecting many *distinct* nonces. The Proxmark3 project ships standalone
solvers for the static case in `tools/mfc/card_only/`; they take the captured
nonce pairs on the command line and recover the key with crapto1's dual-state
recovery. That is the exact capability PCR532 has via `Crapto1Sharp` and the
`staticnested` routines in its libnfc.

These are **offline solvers**: they never touch a reader. Capturing the nonce
pairs is the caller's job.

## Provenance

- Upstream: `RfidResearchGroup/proxmark3`
- Commit: `74bcc8d6ac3c81c5bfcf69b86f344d5b934dfc9c` (2026-11-27)
- Licence: GPL-3.0-or-later (see the headers in each source file)
- Files copied unchanged: `tools/mfc/card_only/{staticnested_0nt,staticnested_1nt,staticnested_2nt,nested_util}.{c,h}`,
  `common/crapto1/{crapto1.c,crapto1.h,crypto1.c}`, `common/{bucketsort.c,bucketsort.h,parity.h}`
- One local addition: `include/common.h` is a minimal compatibility shim. The
  upstream header pulls in the whole Proxmark3 host stack (GPIO config, USB,
  platform detection); these tools only need fixed-width types and basic macros.

`sources.lock` pins the per-file SHA-256 so `make staticnested-verify` can prove
the vendored copy has not drifted.

## Usage

```bash
# two plaintext/keystream pairs from two authentications (static nested)
./staticnested_2nt <uid> <nt1> <ks1> <nt2> <ks2>

# one pair (static encrypted nonce, needs the card to leak more)
./staticnested_1nt <uid> <nt> <ks> <parity...>

# zero known nonces (parity-only variant)
./staticnested_0nt <uid> ...
```

Upstream's own vectors are encoded in `verify.sh` and in `make verify`; all three
tools reproduce the documented keys `FFFFFFFFFF01/02/03`.

## Build

```bash
make -C tools/staticnested            # builds into tools/staticnested/out
make -C tools/staticnested verify     # builds and checks the known vectors
make -C tools/staticnested DEST=../../runtime/linux-amd64   # install into runtime
```

The NFCX toolchain calls the last form from the top-level `make staticnested-build`.
