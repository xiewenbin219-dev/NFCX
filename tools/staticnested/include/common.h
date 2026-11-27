// Minimal compatibility header for the ported proxmark3 card-only tools.
// The upstream header pulls in the whole Proxmark3 host stack; these tools only
// need fixed-width types and the boolean macros.
#ifndef NFCX_PM3_COMMON_COMPAT_H
#define NFCX_PM3_COMMON_COMPAT_H
#include <stdint.h>
#include <stdbool.h>
#include <stddef.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#define ARRAYLEN(x) (sizeof(x) / sizeof((x)[0]))
#define MIN(a, b) (((a) < (b)) ? (a) : (b))
#define MAX(a, b) (((a) > (b)) ? (a) : (b))
#endif
