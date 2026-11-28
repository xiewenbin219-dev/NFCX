# 三代卡（静态 nonce）链路：采集 → 求解 → 验证

## 已打通的三段

| 段 | 位置 | 说明 |
|---|---|---|
| 采集 | `NonceProbe`（`internal/attack/nonceprobe.go`） | 真发 Crypto1 对话，得 (nt, ks)：ks = `Crypto1.Word(rx^uid, true)` |
| 编排 | `StaticNestedAttackService`（`internal/workflow/staticnested_auto.go`） | 收两对样本，交给求解器，再逐把真卡认证 |
| 求解 | `staticnested_2nt`（`internal/attack/staticnested.go`） | 离线，输出候选键 |

命令行：`go run -tags libnfc ./tools/staticnestedrun -seeds KEY@BLOCK -sector N`

## 求解器要的到底是什么（用上游向量钉死）

`Makefile` 里的自检向量：

```
staticnested_2nt 461dce03 7eef3586 ffb02eda 322bc14d ffc875ca   →  key ffffffffff01
```

用 C 版 crapto1 逐项核到：`ks = crypto1_word(state_from_key, nt ^ uid, is_encrypted=0)`
（enc0 列 = ffb02eda / ffc875ca，enc1 列对不上）。而两次的 nt **不同**
（7eef3586 / 322bc14d），所以「两对样本必须共用同一个 nonce」是错的，采集口径已按此修正：
取两次认证各自的 (Next, Keystream)。

`TestStaticNestedSolverRecoversAKnownKey` 用真实求解器二进制跑通这条链路（不是 mock）：
两个不同 nonce、同一把 `FFFFFFFFFFFF`，求解器把它原样吐回来。

## 真机结果（CH340 PN532，卡 UID bd99221a）

```
$ go run -tags libnfc ./tools/staticnestedrun -seeds A0A1A2A3A4A5@7 -sector 0 -samples 4
card: bd99221a  atqa=0004 sak=08
  · collecting nonce/keystream with sector 1 A key A0A1A2A3A4A5
  · solving with nt=0cdc6ec6/ks=5af7e2d3 and nt=0cdc6ec6/ks=5af7e2d3
  · solver reported 110333 candidate key(s)
```

两个关键事实：

1. 这张卡的**重新认证 nonce 恒定**（`0cdc6ec6`），符合「静态 nonce 卡」特征；
2. 但两对样本的 nt 相同，`lfsr_recovery32_dual` 的约束退化成恒等，吐出 **110,333 个候选**，
   逐把真卡认证要按分钟到小时计，实际不可行。

## 结论：PN532 当读卡器这条路走不通未知扇区

`staticnested_2nt` 需要「未知密钥扇区」的 keystream。读卡器侧只能拿到自己发起认证时
的 keystream——那需要已知密钥，解出来的就是已知那把。**真正的 keystream 只能从卡侧拿**：
PN532 进 target 模式（模拟卡），让真实读卡器来认证，从而抓到 nt/nr/ar。这正是 PCR532
里 `libemulate.so` + `EmuPN53XConsoleActivity` 干的事，也是我们和它的最后一个实质差距。

因此下一代工作明确为：给 shim 加 `nfc_target_init` / `TgInitAsTarget` 通路，
实现「模拟一张卡 → 抓一次完整认证 → mfkey32/64 或 staticnested 出键」。

## 验证方法

```bash
go test ./internal/workflow/ -run StaticNested -v        # 含真实求解器的集成测试
go test ./...                                            # 全绿
go run -tags libnfc ./tools/staticnestedrun -seeds A0A1A2A3A4A5@7 -sector 0 -samples 4
```
