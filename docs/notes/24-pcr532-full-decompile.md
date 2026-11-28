# PCR532 全量反编译与逻辑还原

本文记录对 PCR532 两个发行版（Android APK、Windows EXE）的完整反编译过程、产物路径和逐层逻辑还原结论。
所有结论都标注了证据位置（文件:行号）；没有证据的推测单独标注「未证实」。

## 1. 工具链与产物

| 目标 | 工具 | 产物 |
|---|---|---|
| APK 的 dex → Java | jadx 1.5.7 | `~/.hermes/.../rev/jadx_out/sources`（5,486 个 .java，两个 dex 全覆盖） |
| APK 资源 | `unzip` + jadx `--no-res` 分离 | `rev/jadx_res`、`rev/apk_x` |
| EXE 的 .NET → C# | `ilspycmd` 11.2（需 .NET SDK，已装 `~/.dotnet` 8.0.428） | `re/pcr532-cs/app`（3.6 MB）、`re/pcr532-cs/crapto` |
| .so 的 ARM64 → C 伪码 | Ghidra 12.2 headless + 自写 `DecompileAll.java` | `/home/xwb/nfcx/decomp`（12 个库，111,013 行） |

> Ghidra 12.2 只接受 JDK 25（21 和 26 都会被判 unsupported）；JDK 25 用 Adoptium 装到 `re/jdk-25.0.5.1+2`。
> 另有一个坑：Ghidra 拒绝导入路径中含 `.` 开头目录（`~/.hermes/...`），所以 .so 先拷到 `/home/xwb/nfcx/libr`。

业务代码规模（排除 androidx/kotlin/rxjava 等三方库）：`cn/` + `com/dxl/` + `com/pcr532/` 共 452 个 Java 文件。

## 2. APK：真正让卡「秒解」的是按 UID 查云密钥（不是算法）

### 2.1 云端按 UID 取密钥的协议（决定性证据）

`cn/rrg/rdv/activities/tools/NewConsoleActivity.java:1146-1172`，来自「获取密钥」按钮的点击处理器：

```java
int iNextInt = new Random().nextInt(99999);
String strValueOf  = String.valueOf(iNextInt + 2512);        // nonce+2512
String strValueOf2 = String.valueOf((int) getTimestamp());   // stime（秒）
url  = "http://api.aec8.com:88/index.php"
post = "appid=VMkkVJSatj6RLDUs4cgFhUI2kSeNtBVb"
     + "&stime="  + strValueOf2
     + "&nonce="  + iNextInt
     + "&sign="   + md5( md5(strValueOf) + appid + strValueOf2 )
     + "&userid=01&content=Key&data=" + UID.toUpperCase();
```

- 返回体是**按行分隔的 12 位十六进制密钥**，直接落盘成 `ocos.key.txt`。
- 落盘前先复制 `history.key.txt`（历史密钥），**再无条件追加 17 把内置键**：

```
ABCD06130904  ABCD28759655  A754DE67A103  A0A1A2A3A4A5
013940233313  013889343891  888888888888  57454942494E
F89C86B2A961  010203040506  6B7C1D5A3E2D  482AFB09554C
FFFFFF545846  96FFCB903847  96F1CB903839  4D454C2D4300
FEFAEAEAFAFE
```

- 写完后立即 `onekeyread.performClick()`（`NewConsoleActivity.java:1191`）→ 用这份 key 文件跑 mfoc 读整卡。

**所以「秒解」= 服务端已经知道这张卡的密钥（众包喂库），客户端只做一次 HTTP 查询 + 一次 mfoc 认证。** 快与慢取决于服务端有没有这张 UID 的记录，与 PRNG、与算法都无关。

### 2.2 另一条：本地 186 万把云字典

`cn/rrg/rdv/activities/px53x/MfocConsoleActivity.java:229-257`：

```java
file = mdefaultDumpKey + "history.key.txt";
mDefaultCMD = "mfoc  -O " + mDefaultDumpFile + " -f " + file;      // 有历史键
mDefaultCMD = "mfoc  -O " + mDefaultDumpFile;                       // 无历史键
mDefaultCMD = "mfoc  -O " + mDefaultDumpFile + " -I true ";          // 读中国卡 ID
mDefaultCMD = "mfoc  -O " + mDefaultDumpFile + " -U true ";          // 锁 UFUID
mDefaultCMD = "mfoc  -O " + mDefaultDumpFile + " -m " + keyoutfile;  // 二进制云字典
```

云字典来源 `http://129.204.205.124/sec/key.bin`（11,480,358 B = 1,913,393 条 6 字节裸键，去重 1,862,298，按命中频次排序）。

### 2.3 完整解卡命令行（`NewMfocConsoleActivity.java:457-475`）

```java
mDefaultCMD = "mfoc  -O " + dump + " -f " + keyfile + " -x " + classid + " -X 7  -u " + idnickfile;
// 无历史键时去掉 -f；
if (format)        mDefaultCMD += "  -F 1  -W " + dump;   // 格式化并回写
if (quickmode)     mDefaultCMD += " -H 1 ";                // mf_configure_fast
if (readidcard)    mDefaultCMD += " -r 1 ";                // 读 125k ID
if (whid)          mDefaultCMD += " -i 1 ";                // 写 HID
if (rhid)          mDefaultCMD += " -i 0 ";                // 读 HID
```

### 2.4 判定层：先测 PRNG / leak，再选攻击

`cn/rrg/natives/PN53XTagLeaksAdapter.java` 声明三个 native：`isDarksideSupported` / `isNestedSupported` / `isHardnestedSupported`，
实现在 `libpn53x_prng_check.so`。Ghidra 反编译确认该库只有 29 个符号，核心是：

```
nonce_distance(ulong, uint)      // 非带头部的 MSB 距离
validate_prng_nonce(...)         // 判断 nonce 是否遵循标准 PRNG
prng_successor(ulong, uint)
testDarkside()  testNested()  testHardnested()
```

三个 test 各自独立开卡、选卡、发认证、比对 nonce 距离，返回 bool。**这就是「先侦测后选路」。**

### 2.5 中文提示对应的真实分支（`Form1.cs` 同源文案）

- `distance 64，可以尝试密钥破解` —— 距离 64 是健康 PRNG 的典型值（本卡 UID `60 8A C3 A1` 实测恒为 64）。
- `该卡是第三代无漏洞卡，目前只能通过密钥破解来解卡，或者购买变色龙GP来侦测出密钥`。

即：**PCR532 对三代卡也没有加密攻击手段，只能查库。** 这句话直接否掉了「PCR532 用算法破开我们那张卡」的假设。

## 3. EXE：同一个逻辑的 Windows 外壳（MifareOneTool）

`PN532CardReader.exe` 经 Dotfuscator 混淆，但 ilspycmd 项目模式完整还原出 C#，主类即 `MifareOneTool.Form1`（1.34 MB 单文件，控制流被扁平化成 `switch(num)` 状态机，逻辑仍可读）。

### 3.1 全部引擎调用点（逐字）

| 行 | 命令行 |
|---|---|
| 16518 | `mfoc <args> -O "<dump>" -x 3 -H ""` |
| 16557 | `mfoc <args> -O "<dump>" -x 3 ""` |
| 17023 | `cmd /k mfcuk.exe -C -R 0:A -s 1 -S 1 -v 2` |
| 17275 | `mfoc -O nfc-data/tmp/tmp.dump -x 3 -U ""` |
| 20508 | `mfoc <k> -O "<dump>" -H 1 -x 3 -Z 1 -W <out>` |
| 21682 | `mfoc <k> -O "<dump>" -x 3 -g 12 -Z 1 -W <out>` |
| **22319** | **`mfoc <args> -O "<dump>" -x 3 -m nfc-bin/libnfc.db`** ← 密钥破解 |
| 22862 | `mfoc <k> -O "<dump>" -H 1 -x 3` |
| 26745 | `mfoc <args> -O "<dump>" -x 3 -m nfc-bin/libnfc.db` |
| 28709 | `mfoc -O tmp.dump -x 3 -e ""` （只读卡号） |
| 28926/29068 | `mfoc -O tmp.dump -x 3 -q 1 -k 1234<uid>` （克隆） |
| 33141 | `mfoc -O tmp.dump -x 3 -I true` |
| 38719 | `mfoc <args> -O "<dump>" -x 3 -j 1` |
| 42806+ | `--lock` / `--uid` / `--pw`（Proxmark3 侧写卡） |

`nfc-bin/libnfc.db` 由 `n()` 方法下载：`http://www.pn532.com/sec/key.bin`（Windows 版另有一个云端点）。

### 3.2 他们 mfoc.exe 的自证字符串（`strings nfc-bin/mfoc.exe`）

```
The total number of keys is %d, which is expected to take a long time. Please wait patiently!
   The number of keystore starts is
   The number of historical keys is
**** Possible key candidate ****
  Found Key: %c [%012llx]
Cannot open keyfile: %s, exiting
```

**他们自己也承认这个流程「要花很长时间」**——与「20 分钟」完全吻合：20 分钟就是顺序扫库扫到命中的位置。

## 4. .so 全量反编译清单

`/home/xwb/nfcx/decomp/`（Ghidra 无分析导入，调用点未符号化但函数体完整）：

| 文件 | 行数 | 内容 |
|---|---|---|
| libmfoc.c | 67,017 | mfoc 主程序 + `mf_enhanced_auth_static/_s1/_s2/thirdcard` |
| libhard.c | 13,596 | hardnested（采集 + 归约） |
| libmfkey32.c / v2 / 64 | 5,837 / 6,374 / 5,334 | 读卡器侧采样求解器 |
| libmfcuk.c | 5,606 | darkside |
| libemulate.c | 3,134 | 卡模拟 |
| libpn53x_prng_check.c | 719 | 判定层（见 2.4） |
| libcrapto1.c / libmfclassic.c / libnfclist.c / libpn53x.c | 539–915 | 密码学原语、读卡、GPIO |

全量分析版（调用点解析为 libnfc / crapto1 真符号名）在 `/home/xwb/nfcx/decomp_analyzed/`。

### 4.1 他们的 mfoc 自研函数全表（Ghidra 全分析后符号还原，327 个函数中 24 个自研）

```
mf_init                       mf_select_tag              mf_anticollision
mf_configure                  mf_configure_fast          mf_scan_unknowsecotor
mf_enhanced_auth              mf_enhanced_auth_8auto     mf_enhanced_auth_8t3
mf_enhanced_auth_qiantao      mf_enhanced_auth_static     mf_enhanced_auth_static_s1
mf_enhanced_auth_static_s2    mf_enhanced_auth_thirdcard  mf_enhanced_auth_unknowsecotor
nfc_initiator_mifare_auth3    Mfkey32
mf_readid   mf_writeid   mf_readhid  mf_writehid  mf_writehexid   mf_alarm_one  mf_alarm_twice
```

- `mf_scan_unknowsecotor` / `mf_enhanced_auth_unknowsecotor` = 未知扇区的密钥扫描帧（对应他们控制台输出的 `SECTOR %d`）。
- `mf_configure_fast` = `-H 1` 的实现。
- `nfc_initiator_mifare_auth3` = 三段式认证（带奇偶校验位的裸帧），`mf_enhanced_auth_static` 内部调用 `nfc_initiator_transceive_bits` **16 次**——这是我们这版 libnfc shim 至今没导出的 API，也是 static-nested / thirdcard 无法直接移植的根因。
- `mf_enhanced_auth_8auto` / `_8t3` 未在公开资料中出现，应为其私有变体（未证实其语义）。
- `mf_alarm_one` / `mf_alarm_twice` = 读卡器侧蜂鸣提示，非攻击逻辑。

`mf_enhanced_auth_static`（@0x10c0c8）的结构与上游 `mfoc.c:mf_enhanced_auth` 同源：取明文 nonce →
`crypto1_create` → `crypto1_word(param_3+0x144 ^ uid…)` → 4 轮 `crypto1_byte` + 奇偶校验表（`0xf22c0/0x6c9c0/0x3c8b0/0x1e458/0xd938` 查表）→
`prng_successor` 推进 → 再发包。差别只在于 static 变体走裸 parity 帧、且用 `param_7/param_8` 控制静态模式的两阶段。

## 5. 对本卡（UID `60 8A C3 A1`，distance 恒 64）的结论

1. PCR532 的「密钥破解」= `mfoc -m <云密钥库>`，也就是**顺序字典认证**，没有针对三代卡/静态 nonce 的加密攻击。
2. 它能在 20 分钟出结果，唯一解释是**在字典顺序位置 ~1–2 万处命中**（55 ms/次 × 2 万 ≈ 18 分钟）。
3. 我们手上是同一份 `key.bin`（1,862,298 把），所以复现条件完全具备：把 `cloudTop` 开到 2 万以上、单槽、预算 30 分钟，跑到命中即止。
4. 另一条更快的路是它的 UID 云查询 API（2.1），但那是第三方付费服务，且需要其 appid 签名；我们不做非授权调用，只在文档里记录协议。

## 6. 复现验证方法

```bash
# 1) 产物核对
ls /home/xwb/nfcx/decomp | wc -l          # 12 个 .c
wc -l /home/xwb/nfcx/decomp/libmfoc.c     # 67017

# 2) 云端协议核对（不发起请求，只看代码）
grep -n "api.aec8.com" ~/.hermes/profiles/normal/cache/scratch/re/pcr532-apk/cn/rrg/rdv/activities/tools/NewConsoleActivity.java

# 3) Windows 侧密钥破解命令行核对
grep -n "libnfc.db" ~/.hermes/profiles/normal/cache/scratch/re/pcr532-cs/app/MifareOneTool/Form1.cs | head

# 4) 真机复现（插回读卡器后）
stty -F /dev/ttyUSB0 921600 raw -echo
CLOUD_TOP=25000 SCAN_BUDGET=2400 ~/nfcx-test.sh
```
