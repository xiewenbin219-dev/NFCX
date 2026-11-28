# pn532.com 的 Windows 更新包：抓包与反编译结论

## 下载地址（实测）

| URL | 结果 |
|---|---|
| `http://www.pn532.com/update.zip` | **404** |
| `http://www.pn532.com/app/update.zip` | **200，3,757,563 B**（zip，2021-08-29 打包） |

解包 56 个文件、9.0 MB。

## 包内容（可用的部分）

```
PN532CardReader.exe      2021-xx   .NET 客户端（老的，非最新）
ChameleonMiniGUI.exe     2024-07  变色龙 GUI
Crapto1Sharp.dll         .NET 版 mfkey 实现
nfc-bin/mfoc.exe         2025-07  他们的 mfoc fork（x86）
nfc-bin/mfocx64.exe      2025-07  **mfoc-hardnested 0.10.9**（x64）
nfc-bin/mfcuk.exe        2021-12  darkside
nfc-bin/nfc-mfsetuid.exe 2024-06  写 UID
nfc-bin/nfcemulatetag.exe 2021-09 **libnfc 官方模拟标签工具**（nfc_emulate_target）
nfc-bin/libnfc.dll / nfc.dll / nfd.dll / libusb6.dll / pthreadVC2.dll
nfc-bin/blankq.db        1088 B   空白卡模板，不是密钥库
auto_keys/history.db     0 B      空的
Templates/*.txt          卡型模板（S50/S20/iClass/Ultralight）
Languages/*.txt          10 种语言
nfc-data/tmp/trace*.txt  抓包样本（含 Anticollision/Auth 帧）
```

## 反编译

- `mfoc.exe` → Ghidra 12.2（x86:LE:32）全量反编译，**207 个函数**，
  产物 `/home/xwb/nfcx/win/decomp/mfoc.exe.c`（289 KB）。
- PDB 路径泄露构建来源：`L:\new_win\libnfc\mfoc-master\out\build\MFOC-x86-Release\mfoc.pdb`
  → 就是上游 `mfoc-master` 的自家构建。
- `mfocx64.exe` 的 PDB 路径：`mfoc-hardnested-master\x64\Release\mfoc-hardnested.pdb`，
  版本串 `0.10.9 hardnested` —— **和我们 runtime 里已有的 mfoc-hardnested 0.10.9 同版本**，
  没有新东西可捞。
- `nfcemulatetag.exe` 的符号 `nfc_emulate_target` 证实：他们做卡侧模拟用的就是 libnfc 官方
  target 模式，和我们上一步实现的 `nfcx_target_init` 是同一条路。

## 关键判断：三代卡逻辑不在 Windows 版里

Windows 的 `mfoc.exe` 里**没有任何 static/thirdcard 相关字符串**（Android `libmfoc.so` 才有）。
反编译里带 crypto1 奇偶表的函数数量，与「`filter()` 被内联进 crypto1_bit/byte/word + 一个
`mf_enhanced_auth`」完全吻合，不存在额外的 static 变体。

结论：**`mf_enhanced_auth_static/_s1/_s2/thirdcard` 只存在于 Android 的 `libmfoc.so`**，
我们已有的 ARM 反编译（`/home/xwb/nfcx/decomp_analyzed/`）就是这套逻辑的唯一文本，
Windows 包提供不了更多。

## 顺带确认的两件事

1. `auto_keys/history.db` 是**空文件**，包里没有可用密钥。
2. `nfc-bin/libnfc11.dll` 里是一条明文授权串（账号/机器码/md5），属于第三方授权数据，不做处理。

## 对我们的优化清单（按可行性）

1. **硬解流程用 0.10.9**：已确认我们 runtime 的 `mfoc-hardnested` 就是 0.10.9，无需升级。
2. **卡模拟**：方向被官方工具印证，已有 `nfcx_target_init/send/receive`；缺的只是「对端读卡器」。
3. **`-m` 二进制字典**：Windows `mfoc.exe` 有 `Cannot open keyfile` 等串，语义与我们
   `tools/dictscan` + `internal/keys/cloud.go` 等价，不需要再移植。
4. 真正的性能提升只能来自 **baud 921600**（我们的 patched libnfc 支持），本机此刻
   `/dev/ttyUSB0` 已不在（读卡器被拔），无法实测。

## 复现命令

```bash
curl -sSL -o update.zip http://www.pn532.com/app/update.zip   # 3,757,563 B
unzip -q update.zip -d /home/xwb/nfcx/upd/x
strings -n 5 nfc-bin/mfocx64.exe | grep -E "0\.10\.[0-9]|\.pdb"   # 0.10.9 / mfoc-hardnested
strings -n 5 nfc-bin/mfoc.exe    | grep -E "\.pdb"                # mfoc-master
```

## 补充：`mfocx64.exe` 反编译与逐项对照

Ghidra x86-64 全量反编译：**397 个函数**，产物 `/home/xwb/nfcx/win/decomp/mfocx64.exe.c`（720 KB）。

选项表与我们 runtime 里的 `mfoc-hardnested 0.10.9` **完全一致**：

| 选项 | 我们 | Windows |
|---|---|---|
| `-C` 跳过默认键测试 | ✔ | ✔ |
| `-F` 强制提取 | ✔ | ✔ |
| `-P/-T` 探针数与容差 | ✔ | ✔ |
| `-O` 输出 | ✔ | ✔ |
| `-Z` 降内存 | ✔ | ✔ |

**没有私有开关，没有额外能力**——它是同一个上游版本的另一份构建。

## `nfc-data/tmp/trace*.txt` 是什么

是 libnfc/nfc-tools 官方 mfkey64 的测试向量（PM3 trace 格式，`!` 标记错误 parity）：

```
+ 923318:  4 :     60  00  f5  7b          ← auth
+    112:  4 : TAG 82  a4  16  6c          ← Nt
+   6985:  8 :     a1  e4! 58  ce! 6e  ea! 41  e0!
+     64:  4 : TAG 5c! ad  f4  39!          ← At
```

即 `mfkey64 ffffffffffff 9C599B32 82A4166C A1E458CE 6EEA41E0 5CADF439`
——正是我们 `make verify` 里那条向量。没有新数据。
