// Minimal shim for the upstream header the mfkey32 tools include but never use.
// Keeps the vendored sources byte-identical to upstream (see sources.lock).
#ifndef NFCX_UTIL_POSIX_SHIM_H
#define NFCX_UTIL_POSIX_SHIM_H
#include <stdint.h>
static inline void msleep(uint32_t ms) { (void)ms; }
#endif
