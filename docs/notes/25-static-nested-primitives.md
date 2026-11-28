# 从 PCR532 的 mf_enhanced_auth_static 打通底层原语

## 缺口是什么

`mf_enhanced_auth_static`（libmfoc.so @0x10c0c8，4532 字节）在整个流程里调用 **16 次 `nfc_initiator_transceive_bits`**，
并伴随 `nfc_device_set_property_bool(NP_HANDLE_PARITY, false)`。上游 mfoc 的 `mf_enhanced_auth` 走的是同一套机制：

```c
ArEncPar[i] = filter(pcs->odd) ^ oddparity(Nr[i]);        // 自己算奇偶位
nfc_device_set_property_bool(pdi, NP_HANDLE_PARITY, false); // 关掉库的奇偶处理
nfc_initiator_transceive_bits(pdi, pbtTx, 64, pbtTxPar, ...);
```

而我们这版 libnfc shim 只导出了 `nfc_initiator_transceive_bytes`，所以一直在「发包」这一层就断了。
这轮的改动就是把这一层补齐。

## 已落地（commit `b77e9a8` + `aa84ca9`）

| 层 | 内容 |
|---|---|
| C shim | `nfcx_reader_transceive_bits`：调用方给 payload 和**自己的 parity 位**，返回原始响应位 + 卡的 parity |
| C shim | `nfcx_reader_transceive_raw`：关掉 CRC 与 easy framing 发字节，拿回未被处理的应答（抽明文 nonce 用） |
| Go 能力接口 | `nfc.BitFrame{Data,Parity}` + `nfc.RawTransceiver{TransceiveRaw, TransceiveBits}`，独立于 `Reader`，普通读写路径不受影响 |
| Go 实现 | `libnfc.Reader.TransceiveRaw/TransceiveBits`：要求已选卡、走 `beginOperation` 取消/中断框架、交换后主动作废卡片选择（Crypto1 状态已失配） |
| 密码学 | `internal/attack/crypto1.go`：Crypto1 状态机（odd/even 分裂 LFSR、filter、bit/byte/word、LFSR 重建）+ `PRNGSuccessor` |

## 正确性证据

`internal/attack/crypto1_test.go` 的期望值不是手算的，是把 `tools/staticnested/src/crypto1.c`（Proxmark3 crapto1 原版）
编译成小 harness 跑出来的：

```
key=ffffffffffff odd=00ffffff even=00ffffff  bytes=ff3f219f word=8e61e36b
key=a0a1a2a3a4a5 odd=0033bb33 even=0008084c  bytes=70d5ca79 word=481de40e
key=000000000001 odd=00000000 even=00000008  bytes=50129648 word=82b298ed
prng(12345678,1)=091a2bbc  prng(12345678,32)=8b92ec40  prng(608ac3a1,64)=db983029
```

parity 期望值同样来自 C：`oddparity()` 取 mfoc `nfc-utils.c` 的实现
（`(0x9669 >> ((bt ^ (bt>>4)) & 0xF)) & 1`），验证 `0x00→1, 0x01→0, 0x60→1, 0xde→1, 0xff→1`。

全部通过：

```
ok  github.com/BennyThink/NFCX/internal/attack   1.210s
go build -tags libnfc ./...                      OK
go test ./...                                    全绿
```

## 下一步（尚未做）

1. 照 `mf_enhanced_auth_static` 的伪码实现 prober：明文 0x60 → 取 Nt → `NewCrypto1(key)` →
   `Word(uid^nt,0)` → 4 轮 `Byte` 算 Ar + `filter(odd)^oddparity` 组帧 → `TransceiveBits` → 收 `{Auth}`。
2. 用同一个 `_s1/_s2` 两阶段采样，喂给已有的 `tools/staticnested/out/staticnested_2nt` 求解。
3. 真机验证：`distance` 恒 64 的卡（UID `60 8A C3 A1`）上对比 nested 与 static-nested 的成功率。

## 验证方法

```bash
cd /home/xwb/data/hermes/project/nfcx-flutter
go test ./internal/attack/ -run "Crypto1|PRNG|Parity" -v   # 5 个用例
go test ./internal/nfc/libnfc/ -run Transceive -v           # 3 个用例（parity 不被改写、裸帧作废选卡）
go build -tags libnfc ./...                                 # C 侧编译链接
```

## 真机验证（2026-11-28，CH340 PN532 @115200，卡 UID `bd 99 22 1a`）

`tools/nonceprobe` 跑通整段 mfoc 对话，每一步都用 suc3 校验把关：

```
$ go run -tags libnfc ./tools/nonceprobe -samples 3
card: bd 99 22 1a  atqa=0004 sak=08
preflight authenticate: ok (sector 1 A)
uid=bd99221a  samples=3  median=0  static=false
  [ 1] nt=bea42324  suc3=0cdc6ec6  distance=54341
  [ 2] nt=0cdc6ec6  suc3=0cdc6ec6  distance=0
  [ 3] nt=0cdc6ec6  suc3=0cdc6ec6  distance=0
verdict: nonce 距离最大 54341，远超嵌套搜索窗口 ±40，Nested 不可行
```

同一张卡上 mfoc 0.10.7 的结果是 `distance 65439` ×4 后 `No success, maybe you should increase
the probes`——结论一致（嵌套不可行），数值差异来自 mfoc 循环里「from」取的是上一轮 `suc(NtLast,32)`
而不是本轮明文 nonce（见 `mfoc.c:880`），不是度量误差。

### 调试过程中被真机抓出来的三个错

1. **认证命令块号**：`Auth[1]` 必须是**扇区尾块**（`t.sectors[e].trailer`，扇区 1 → 块 7），
   我最初发的是扇区号 1（＝块 1，属于扇区 0），卡接受后返回 nonce，但后续加密帧用的是扇区 1 的密钥，
   卡 NAK，报 `transceive_bits returned -20`。改正后立刻通过。
2. **`NP_HANDLE_CRC` 必须整段关着**：mfoc 在对话开始时关掉就不再打开，否则加密帧会被加上尾部 CRC，
   卡判为坏帧（同样是 -20）。
3. **`nonce_distance` 取模 65535 而不是 65536**：原来用 uint16 减法，每个距离都差 1，
   和 mfoc 的数字对不上；照 `crapto1.c:363` 改成 `(65535 + dist[to] - dist[from]) % 65535` 后完全一致。

另外 `nfcx_reader_transceive_bits` 里需要显式 `NP_HANDLE_PARITY=false`，否则 libnfc 会用自己的
parity 覆盖调用方计算的位，恰好毁掉整个攻击的前提。
