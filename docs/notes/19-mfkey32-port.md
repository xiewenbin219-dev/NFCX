# mfkey32 / mfkey32v2 移植

来源：`RfidResearchGroup/proxmark3`，commit `74bcc8d6ac3c81c5bfcf69b86f344d5b934dfc9c`，
路径 `tools/mfc/card_reader/{mfkey32.c,mfkey32v2.c}`，GPL-3.0-or-later。
文件逐字节原样保存，SHA-256 记在 `tools/staticnested/sources.lock`；只额外补了一个
`include/util_posix.h` 空壳（上游 include 了但没用）。

## 为什么加

PCR532 的 `NativeMfKey32.decrypt4IntParams(uid, nt, nr0, ar0, nt1, nr1, ar1)` 就是 **mfkey32v2**：
拿两次读卡器认证交互（7 个 32 位字）离线反推密钥。这类卡（读卡器侧可采样的静态/弱 nonce 卡）
不需要再和卡通信，纯算力几毫秒到一秒出结果，是「秒解」的另一条腿。

- `mfkey32`：6 字 `uid nt nr0 ar0 nr1 ar1`（同一个 tag nonce，两次读卡器挑战）
- `mfkey32v2`：7 字 `uid nt0 nr0 ar0 nt1 nr1 ar1`（两个不同 tag nonce，moebius）

## NFCX 里的位置

| 层 | 文件 |
|---|---|
| 求解器 | `tools/staticnested/src/mfkey32.c`、`src/mfkey32v2.c` |
| 引擎 | `internal/attack/mfkey32.go`（`Mfkey32Engine`，含 `ParseMfkey32Input` 六/七字与 `key=value` 解析） |
| 工作流 | `internal/workflow/mfkey32.go`（先求解，再**用真卡认证**，通过才写键库；UID 不匹配直接拒绝） |
| 绑定 | `app/mfkey32.go`（`RecoverMfkey32` / `GetMfkey32Status`） |
| UI | 密钥库 →「采样解卡（mfkey32）」 |

一致性：与静态解卡一样，求解器输出只当候选，重建的密钥必须在本卡上认证成功才入库，
避免求解器碰撞污染键库。

## 验证

```bash
cd ~/data/hermes/project/nfcx-flutter
make -C tools/staticnested verify          # 4 组 staticnested + 3 组 mfkey 向量
go test ./internal/attack/ -run Mfkey32 -v # 走真实二进制，复现上游向量
go test ./internal/workflow/ -run Mfkey32 -v
```

实测（本机，2026-11-27）：

```
mfkey32   recovered FFFFFFFFFFFF in 543ms
mfkey32v2 recovered A0A1A2A3A4A5 in 329ms
mfkey32v2 recovered FFFFFFFFFFFF in 646ms
```

CI 的 `Build AppImage` 会在打包后直接跑 `mfkey32`/`mfkey32v2` 的上游向量，
文件缺失或结果不对就红。
