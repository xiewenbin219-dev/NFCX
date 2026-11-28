# PCR532「秒解」逆向结论

反编译对象：`pcr532.apk`（12,027,903 B，md5 `b60a6146d82bbb978d53772c9f278f6b`），工具 jadx 1.5.7。

## 结论先行

「秒解 / 极速解卡」不是算法优势，是**云密钥库**：

1. 首次使用会从厂商服务器下载一个密钥字典：
   ```java
   downloadApktoappDir("http://129.204.205.124/sec/key.bin", this.keyoutfile)   // MfocConsoleActivity.java:255
   ```
2. 拿到之后用**自己魔改的 mfoc** 跑字典：
   ```java
   NativeMfoc.startExecute(mfocCmd.toString())   // 形如: mfoc -O dump.mfd -m key.bin
   ```
   上游 mfoc 没有 `-m`，这是他们的私有分支（同分支还多了 `-I`（读中国卡 ID）、`-Z`、`-U`（锁 UFUID）、`-W`（写文件））。
3. 每次解卡成功后客户端**回传**结果，包括卡 UID、密钥、账号、位置、机型：
   ```java
   String data = "uid=" + uid + "&keya=" + ... + "&keys=" + ... + "&type=gpu&account=" + ...
   String url = "http://129.204.205.124/sec/db.php?" + ((data + "&") + "sign=" + md5.getMD5(data));
   ```
   所以那个库是**众包**喂大的：别人解过的卡，你就能秒解。

## key.bin 实测

```
bytes: 11,480,358  (/6 = 1,913,393 条记录)
unique: 1,862,298  duplicates: 51,095
前 12 条: FFFFFFFFFFFF A0A1A2A3A4A5 D3F7D3F7D3F7 000000000000 B0B1B2B3B4B5 1A982C7E459A …
```

即：**纯 6 字节裸密钥串接，按命中频次排序**，没有 UID 索引。所以「快」的一半来自库大（1.86M vs 上游 703），另一半来自命中早退 + 高波特率。

其它加速点（同一 APK 内）：

- `NativeMfoc` 暴露 `SetSerialBaudRate(...)`，把 PN532 串口提到 921600，单次认证从 ~5 ms 降到 < 1 ms。NFCX 侧已在 UART 适配层实现同样的提速。
- `NativeMfKey32.decrypt4IntParams(uid, nt, nr, ar, nt2, nr2, ar2)` 走 `mfkey32`，配合 Chameleon 类设备做静态 nonce 秒解。
- `mfcuk_alllock`（爆破全加密）→ Darkside 拿到第一把键后立刻转 Nested/StaticNested。

## NFCX 的实现（本仓库）

不做任何云端回传，也不打包厂商字典，只把**机制**做进去：

| 位置 | 内容 |
|---|---|
| `internal/keys/cloud.go` | `LoadCloudDictionary`：自动识别裸 6 字节二进制（key.bin）或文本字典，按原顺序去重 |
| `internal/workflow/keyscan.go` | 三档扫描 `core → cloud（限 CloudLimit，默认 2000）→ extended`，`TimeBudget` 到时提前收手并置 `BudgetExhausted` |
| `internal/workflow/key_recovery.go` | 第 1 步字典扫描带上云字典、限额与预算 |
| `app/cloudkeys.go` | 运行时装载：`NFCX_CLOUD_KEYS` > 可执行文件同级 `key.bin` > `~/.config/nfcx/key.bin` > `~/.local/share/nfcx/key.bin` |
| `app/bindings.go` | `GetCloudDictionaryStatus` / `SetCloudDictionaryPath` / `SetCloudKeyLimit` |

命中即入库：云字典里的键在认证通过后才 `<store>.Add` + `Verify`，不会把 186 万条塞进键库（那会吃掉几百 MB 内存）。

**一处真正的提速**：云字典档**命中即停**（`stopOnHit`），并且命中后直接跳过扩展档。
拿到一把键之后剩下的扇区交给 Nested / StaticNested 推导，比把 2000 把字典刷满 32 个槽位快一到两个数量级。
`KeyScanResult.CloudHits` 记录这次命中了几档，UI 的第 1/5 步消息会显示 `[云字典]`。

## 使用

```bash
# 方式一：环境变量
export NFCX_CLOUD_KEYS=$HOME/.config/nfcx/key.bin
export NFCX_CLOUD_TOP=2000      # 每轮扫描最多试多少把（默认 2000）
export NFCX_SCAN_BUDGET=120     # 字典扫描总预算（秒），0 = 不限

# 方式二：把 key.bin 丢到 ~/.config/nfcx/key.bin，启动即自动加载
```

## 验证方法

```bash
cd ~/data/hermes/project/nfcx-flutter
# 单元测试（合成字典，不依赖外部文件）
go test ./internal/keys/ ./internal/workflow/ -run Cloud -v
# 真实字典（1.86M）加载 + 去重
NFCX_CLOUD_KEYS=/path/to/key.bin go test ./internal/keys/ -run TestLoadRealCloudDictionary -v
# 起应用后看 stderr 首行是否为 "cloud dictionary: 1862298 unique keys from ..."
```

## 实测边界（2026-11-28）

失败认证在真机上是 ~80 ms/次（卡不回包，读卡器等超时），所以云字典档不是"越大越强"：
800 把 × 17 个未知槽 ≈ 18 分钟。现在默认 **300 把 / 最多 2 个槽 / 90 秒预算**，
命中一把立刻交给 Nested，命中不了就转攻击。可用 `NFCX_CLOUD_TOP`、`NFCX_CLOUD_SLOTS`(面板 slots)、
`NFCX_SCAN_BUDGET` 调整。

## 边界

- `key.bin` 是厂商云端数据，公开可下载但不属于本仓库；仓库不内置、不再分发。
- NFCX 不上传任何密钥到任何服务器。
- 若目标卡不在字典里且不可 Darkside，仍然回到 Nested/Hardnested 的常规路径，不存在「保证 1 分钟」的魔法。
