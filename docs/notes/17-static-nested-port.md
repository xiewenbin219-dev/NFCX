# Static-nested 移植记录

日期：2026-11-27

## 为什么需要它

`mfoc`（nested）、`mfcuk`（darkside）、`mfoc-hardnested` 都依赖「收集大量**不同**的 nonce」。
静态 nonce / 静态加密 nonce 卡（FM11RF08S 一类）不提供这种序列，三个引擎全部失效——
这正是 PCR532 能解、NFCX 解不了的那一档。

PCR532 的解法（逆向自 `pcr532.exe` / `pcr532.apk`）：

- 安卓：`libmfoc.so` 里的 `static_nest_bool` / `mf_enhanced_auth_static[_s1/_s2]`，
  以及 `lfsr_recovery32_dual` 式的双状态恢复。
- Windows：静态能力**不在** `mfoc.exe` 里（其 `mfoc.exe` 只有 hardnested 回灌字符串），
  而在 `PN532CardReader.exe`（.NET）配合 `Crapto1Sharp.dll`（同样是双 nonce 恢复）。

## 已移植的内容

`tools/staticnested/` —— 原样移植 Proxmark3 的 `tools/mfc/card_only/` 离线求解器：

| 文件 | 作用 |
|---|---|
| `staticnested_2nt.c` | 两组 (nt, ks) 的双状态恢复，静态嵌套主路径 |
| `staticnested_1nt.c` | 一组 nonce 的变体 |
| `staticnested_0nt.c` | 仅 parity 的零 nonce 变体 |
| `nested_util.c` | 候选枚举 + 多线程 |
| `crapto1.c` / `crypto1.c` / `bucketsort.c` | crapto1 数学库（含 `lfsr_recovery32_dual`） |
| `include/common.h` | 本地最小兼容头（上游头会拖进整个 Proxmark3 宿主层） |

- 上游：`RfidResearchGroup/proxmark3` @ `74bcc8d6ac3c81c5bfcf69b86f344d5b934dfc9c`
- 许可：GPL-3.0-or-later（`tools/staticnested/LICENSE` 全文随包分发）
- 逐文件 SHA-256 固定在 `tools/staticnested/sources.lock`

## 验证

```bash
make -C tools/staticnested verify
# staticnested verify: 4 vectors recovered the expected keys
```

用的是上游自带的向量（`staticnested_2nt_test.sh`），期望密钥
`FFFFFFFFFF01/02/03/04`，四个全部命中。

CI 里两处把关：

- `Check` 工作流（Linux/macOS）：`make -C tools/staticnested verify`
- `Build AppImage` 工作流：构建进 runtime，并断言打进 app 的三个工具能跑出 `ffffffffff01`

## 还没做的（明确列出）

1. **nonce 采集**。求解器是离线的，输入 `(uid, nt, ks)`。PN532 侧抓这两组数据需要
   mfoc 里 `mf_enhanced_auth` 那套原始帧 + parity 控制，NFCX 的 libnfc 绑定目前
   没有暴露「带 parity 的裸 transceive」。这是下一步的主体工作。
2. **Go 侧接线**：把工具接成一个 attack engine（`internal/attack/staticnested.go`），
   并在 `key_recovery` 的第 4 步（hardnested 之后）加一条 static 分支。
3. 真机验证需要一张静态 nonce 卡 + PN532。
