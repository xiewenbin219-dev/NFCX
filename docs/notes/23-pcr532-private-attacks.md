# PCR532 私有攻击函数：反汇编存档与后续计划

## 已取得的证据（可复核）

`readelf -sW apk_x/lib/arm64-v8a/libmfoc.so`（.so 被 strip，但动态符号表仍导出这四个）：

```
000000000000994c  1680 FUNC GLOBAL DEFAULT mf_enhanced_auth_thirdcard
000000000000c0c8  4532 FUNC GLOBAL DEFAULT mf_enhanced_auth_static
000000000000d2d0  3304 FUNC GLOBAL DEFAULT mf_enhanced_auth_static_s1
000000000000dfb8  4260 FUNC GLOBAL DEFAULT mf_enhanced_auth_static_s2
00000000001390d0     1 OBJECT GLOBAL DEFAULT static_nest_bool
```

反汇编（`llvm-objdump -d`，本目录）：

| 文件 | 行数 | 说明 |
|---|---|---|
| `mf_enhanced_auth_thirdcard.asm` | 426 | 三代卡通道 |
| `mf_enhanced_auth_static.asm` | 1139 | 静态加密 nonce 主路径 |
| `mf_enhanced_auth_static_s1.asm` | 832 | 静态变体 1 |
| `mf_enhanced_auth_static_s2.asm` | 1071 | 静态变体 2 |

## `mf_enhanced_auth_thirdcard` 的调用画像

```
nfc_device_set_property_bool ×6   (framing / parity / crc 反复切换)
nfc_initiator_transceive_bits  ×2   ← 带 parity 的裸帧收发
nfc_initiator_transceive_bytes ×1
crypto1_create / crypto1_byte ×3 / crypto1_word ×2 / crypto1_destroy
prng_successor ×3   oddparity ×3   iso14443a_crc_append ×2
常量：0x60 0x5c 0x40 0x20 0x1f 0x168
```

骨架与上游 `mfoc.c:922 mf_enhanced_auth` 相同；差异在于它用
`nfc_initiator_transceive_bits` 自己拼 parity 位，而不是依赖
`nfc_initiator_mifare_cmd` 的干脆响应。这正是我们这版 libnfc 绑定没有暴露的能力。

## 关键判断：这张卡是不是 static-nonce

mfoc 的 distance 探针给出 **恒定 64**（相邻两次认证间 PRNG 前进 64 步），
说明 tag nonce **不重复**。static-nonce 攻击要求 nonce 相同，
因此 `mf_enhanced_auth_static` 系列对这张卡大概率无效；
真正对应的是 `mf_enhanced_auth_thirdcard`（三代卡通道）。

佐证：PCR532 自己的界面文案（`NewMfocConsoleActivity`）写着

```
thirdcard            → "三代无漏洞卡请切换到专家模式解卡"
你可以使用hardnested破解 → "国产兼容卡建议使用电脑版PCR532 hardnested解码"
```

即：三代无漏洞卡在他们 App 里也解不了，要转 hardnested。我们看到的
hardnested ETA 27h 与他们走的是同一条路，差别在采集质量。

## 后续实现计划（按性价比排序）

1. **libnfc shim 暴露 `nfcx_transceive_bits`**（libnfc 1.8 本身有该函数）。
   独立提交 + 单测，不影响现有路径。
2. **`tools/staticcapture`**：以 mfoc.c 的 `mf_enhanced_auth` 为蓝本写一个
   采集工具，抓 `(uid, nt, ks)` 两对，喂已移植的 `staticnested_2nt`。
   即使这张卡不是 static-nonce，也能覆盖那类卡。
3. **三代卡通道**：按 `mf_enhanced_auth_thirdcard.asm` 的收发时序复刻。
   需要上面第 1 步的 parity 收发能力。
4. **hardnested 采集质量**：尝试更多 nonce、校准 `-T`，看能否把 ETA 从 27h 拉下来。

## 已知的硬件/驱动事实（这批实验的副产品）

- 失败认证 ~55 ms @921600（18.3/s），~82 ms @115200（12/s）。
- libnfc 跑完会把 CH340 的 tty 留坏 → 下次 open 报
  `Serial port already claimed`；`stty -F <port> 115200 raw -echo` 100% 清掉。
- 芯片 divider 跨 reset 保留：一次失败的提速会让读卡器停在 921600，
  必须靠补丁 0008 的回滚逻辑才不会被锁死。
