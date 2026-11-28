# 为什么 PCR532 用 mfoc 20 分钟能出，而这张卡不行

## 结论先行

20 分钟那次的卡（UID `60 8A C3 A1`）和现在插着的卡（UID `bd 99 22 1a`）**不是同一种 PRNG 行为**：

| 卡 | nonce distance | mfoc nested 是否可行 |
|---|---|---|
| `60 8A C3 A1` | 恒定 **64**（健康 PRNG） | 可行，20 分钟能跑完 |
| `bd 99 22 1a` | 恒定 **65439**，且嵌套 nonce 恒为 `0cdc6ec6` | 不可行（静态 nonce 卡） |

## mfoc nested 的判定条件（`mfoc.c:852-880`）

```c
for (k = 0; k < probes; ++k) {
  mf_enhanced_auth(..., 'd', ...);              // 采 distance
  printf("probe %d, distance %d", k, d.median);
  for (n = 0; n < sets; n++) {
    mf_enhanced_auth(..., 'r', ...);            // 真正恢复
    fprintf(stdout, ".");
  }
}
```

恢复时用中位数跳 PRNG：

```c
NtProbe = prng_successor(Nt, d->median - d->tolerance);
```

**前提是 distance 稳定且中位数有意义**。

## 实跑证据（卡 `bd 99 22 1a`）

1. `mfoc -k a0a1a2a3a4a5 -O /tmp/bd.mfd`（默认参数，60 次探针）：
   每次 `distance 65439`，每个探针后 5 组恢复尝试，**全部失败**，dump 0 字节。
2. 我们自己的 `NonceProbe` 直接量：明文 nonce 每次不同，但**嵌套回复恒为 `0cdc6ec6`**，
   因此 `distance(明文, 嵌套)` 在 53k–54k 之间乱跳，没有任何稳定的中位数可用。
3. 只有 sector 1/2/3（`A0A1A2A3A4A5`）与 10–15（`FFFFFFFFFFFF`）是已知的，其余扇区打不开。

## 云字典这条也排除了

- `key.bin` 前 **34,390** 把逐把认证 sector 0 Key A，**0 命中**（22 分钟，26 次/秒）。
- 多槽（0,4–9 × A/B）扫前 1,000 把，同样 0 命中。
- 全量 1,862,298 把按 26 次/秒需 **20 小时**，与「20 分钟」不符。

`A0A1A2A3A4A5` 在 key.bin 第 12 位——这就是 PCR532 那次「20 分钟」里字典部分的真实耗时：**几秒**。
剩下的时间全在 mfoc 的探针与 nested 恢复上，而那条路要求 PRNG 健康（distance 小且稳定）。

## 所以

- **`60 8A C3 A1`**：插回来，用 `mfoc -k a0a1a2a3a4a5 -O` 就能复现「20 分钟解出」。
- **`bd 99 22 1a`**：mfoc 的 nested 天然不可行；PCR532 自己也会把它判成
  「第三代无漏洞卡，只能密钥破解 / 变色龙侦测」。这不是我们实现的问题，是卡的性质。

## 复现命令

```bash
# 健康 PRNG 卡（60 8A C3 A1）
LIBNFC_DEVICE=pn532_uart:/dev/ttyUSB0:115200 mfoc -k a0a1a2a3a4a5 -O /tmp/card.mfd

# 静态 nonce 卡（bd 99 22 1a）：用来确认 distance 恒定
go run -tags libnfc ./tools/nonceprobe -key A0A1A2A3A4A5 -block 4 -samples 5

# 字典扫描（PCR532 的「密钥破解」等价物）
go run -tags libnfc ./tools/dictscan -dict ~/.config/nfcx/key.bin -sectors 0 -keytypes A -limit 80000
```
