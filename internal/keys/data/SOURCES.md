# Built-in MIFARE Classic key provenance

NFCX ships two dictionaries, concatenated in this order and de-duplicated at
load time (`internal/keys/store.go`, `Builtin()`):

1. `data/common.dic` — the conservative transport/demonstration list.
2. `data/extended.dic` — the extended vendor and community list (646 additional
   keys; 703 built-in keys in total after merging).

Scan order is file order, so the well-known defaults are always tried first and
the extended list costs nothing when a default already hits.

## common.dic

The conservative NFCX list is derived from the public default-key lists used
by the nfc-tools projects `mfoc` and `libnfc`/`nfc-mfclassic`. It intentionally
contains only broadly documented transport and demonstration keys.

- libnfc release: 1.8.0
- libnfc commit: `f02ff51449240102c27a97173dc495e8e7789046`
- libnfc upstream: <https://github.com/nfc-tools/libnfc>
- mfoc release line: `0.10.7`, `src/mfoc.c` `defaultKeys`
- mfoc upstream: <https://github.com/nfc-tools/mfoc/blob/mfoc-0.10.7/src/mfoc.c>
- Imported into NFCX: 2026-09-12

## extended.dic

Imported 2026-11-27 from the dictionary shipped inside the PCR532 Android
application (`assets/default_keys.txt`: 677 unique keys, 646 of them new to
NFCX). That file aggregates public collections: the mfoc defaults, the mfterm
dictionary (`github.com/4ZM/mfterm`), several archived pastebin lists, the
0x9000 blog default-key page, the historical mifare-key-cracker downloads, and
the Proxmark3 / RfidResearchGroup community lists.

These are public vendor, transport and community defaults. They were not
obtained by extracting keys from any specific deployment, and NFCX still
verifies every key against the card through libnfc before treating a sector as
recovered.

## Scope

The dictionaries exist so a dictionary-only read succeeds on cards whose keys
are vendor defaults. Everything beyond that (Nested, Darkside, Hardnested) still
requires an authorised card and a reader that exposes raw framing; see
`docs/notes/10b-hardnested-integration.md`.

The values are normalized to uppercase and deduplicated by the NFCX parser.
