# NFCX (Flutter 重写实验 → 回归原版 UI) — 续做上下文

最后更新：2026-11-27

## 目标

把 `BennyThink/NFCX`（Go + Wails 的 MIFARE Classic 桌面工具）做成**能力最强的解卡工具**。

**方向变更（2026-11-27，用户指令）**：放弃 Flutter 前端，UI 回归上游原版 Wails 前端（`frontend/` 未改动）。
`flutter_app/` 为本轮实验产物，待删除确认中；`cmd/nfcx-engine` + `internal/engine` 为无头 sidecar（非 Flutter 依赖），暂保留以便脚本化与 CI 冒烟。

## 已完成

| 项 | 证据 |
|---|---|
| 内置字典 57 → **703** 把 | `internal/keys/data/extended.dic`（646 新增，源自 PCR532 APK `assets/default_keys.txt` 677 把），`go test ./internal/keys` 通过 |
| 读卡器闸门放宽 | `internal/device/manager.go`：`pn532_uart/i2c/spi/pn53x_usb` 全开，另有 `NFCX_ATTACK_ANY_READER=1` 兜底 |
| Darkside 不再限 1K | `internal/nfc/card.go` 新增 `SupportsDarkside`（Mini/1K/4K），`internal/attack/mfcuk.go` 与 `internal/workflow/key_recovery.go` 同步 |
| static-nonce 快速失败 | `internal/attack/nonce.go` `detectStaticNonce`，接入 `mfoc.go` 与 `hardnested.go`，避免 6 小时空转 |
| 两阶段字典扫描 | `internal/workflow/keyscan.go`：核心档命中为零就停，报 `NeedsAttack` 直接转攻击；每扇区只选卡一次 |
| 字典分档 | `internal/keys/store.go` `BuiltinTiers` / `CandidatesInTier` / `Tier` |
| 选卡去重 | 每扇区一次 `selectExpectedCard`（原为每条候选一次），仅异常时重选重试一次 |
| PN532 上速率 | `third_party/libnfc/patches/0006-pn532-uart-apply-configured-baudrate.patch` + `NFCX_PN532_BAUD`（见 `docs/notes/16-pn532-uart-baud.md`） |
| CI 出带运行时的 AppImage | `.github/workflows/build-appimage.yml`（push/手动触发），断言 libnfc 导出 `pn53x_set_serial_baudrate` + 四个引擎齐全 + 自检通过 |
| export 白名单坑 | autotools 用 `-export-symbols-regex` 隐藏符号，补丁需同时改 `Makefile.am` 与 `Makefile.in` |
| static-nested 移植 | `tools/staticnested/`（Proxmark3 `74bcc8d6`，GPL-3.0）+ `internal/attack/staticnested.go` + `internal/workflow/staticnested.go` + `app/staticnested.go` + 前端「静态解卡（nonce）」弹窗 |
| 提交 | `0f5ff05` 字典/闸门、`d0e33fe` 上下文、`4423214` 扫描、`1e5cfcf` 波特率、`854852d` CI、`e80acb8` 导出符号、`ae64848` 求解器移植、`<本次>` Go/UI 接线 |

## PCR532 逆向结论（决定后续路线）

样本：`http://120.24.245.232/app/pcr532.apk`，12,027,903 B，md5 `b60a6146d82bbb978d53772c9f278f6b`，
解包副本在 `~/.hermes/profiles/normal/cache/scratch/rev/apk_x/`。

- 原生层 = libnfc 全家桶：`libnfc / libmfoc / libmfcuk / libhard / libcrapto1 / libmfkey32{,v2} / libmfkey64 / libpn53x_prng_check / libemulate / libnfclist / libmfclassic / libtermux`，4 个 ABI。
- `libmfoc.so` 为**魔改版**：含 `static_nest_bool`、`mf_enhanced_auth_static[_s1/_s2]`、`nfc_initiator_mifare_cmd_static`、`static_card`、`testDarkside`、`attackmfkeys`，以及 `PCR532 hardnested:hard %012llx %d A %d A` 回灌字符串。
- `libhard.so` 命名空间 `cn/rrg/natives/HardnestedTools`（RRG / Proxmark3 系）。
- 字典 677 把；Darkside 模板 `assets/mfcuk_tmpl_{ratb,oyster,skgt}.mfd`。
- 上游 `nfc-tools/mfoc` master **没有** `static_nest`（已核实 `src/mfoc.c` 抓取），属私有 fork。

## 仍未具备（按收益排序）

1. **static nested**：私有 fork 才有，上游没有；需自研或找社区 fork（`mf_enhanced_auth_static` 同名实现）。
2. **mfkey32/64**：需要 reader↔tag 认证帧，PN532 侧采集路径未打通。
3. **硬卡（FM11RF08S 静态加密 nonce）**：libnfc 系无解，只有 Proxmark3 staticnested / unfamous。
4. ~~CI 未接 native toolchain~~ —— 已完成：`Build AppImage` workflow 每次 push 产出
   `NFCX-<version>-linux-amd64.AppImage`（9.2 MB），内含 libnfc 1.8.0 + mfoc + mfcuk +
   mfoc-hardnested + nfc-mfsetuid。

## 验证命令

```bash
cd /home/xwb/data/hermes/project/nfcx-flutter
go build ./... && go test ./...
python3 -c "import re,glob;ks={l.strip().upper() for f in glob.glob('internal/keys/data/*.dic') for l in open(f) if re.fullmatch(r'[0-9A-Fa-f]{12}',l.strip())};print(len(ks))"
grep -n attackDrivers -A6 internal/device/manager.go
grep -rn "SupportsDarkside" internal/nfc/card.go internal/attack/mfcuk.go internal/workflow/key_recovery.go
```

## 环境

- Go 1.26.5，Flutter 3.47.6（`/home/xwb/data/flutter`，本轮弃用），appimagetool `/home/xwb/.local/bin`
- 代理 `http://127.0.0.1:7890`（GitHub 直连不稳时使用）
- 仓库级 git 身份：`xiewenbin219-dev <dev@localhost>`（全局未配置）

## PCR532「秒解」逆向（2026-11-27，见 docs/notes/18-pcr532-cloud-dictionary.md）

- 反编译 `pcr532.apk`（jadx 1.5.7，12,027,903 B / md5 b60a6146d82bbb978d53772c9f278f6b）。
- 秒解本质 = **云密钥库**：`MfocConsoleActivity` 下载 `http://129.204.205.124/sec/key.bin`，
  再跑自有 mfoc 分支的 `-m key.bin`；每张卡解完后由 `sec/db.php` 回传 UID+密钥（众包喂库）。
- `key.bin` 实测：11,480,358 B = 1,913,393 条 6 字节裸记录，去重后 **1,862,298** 把，按命中频次排序，无 UID 索引。
- 其它加速点：`SetSerialBaudRate`（PN532 提到 921600）、`mfkey32`（静态 nonce）、`mfcuk` 全加密爆破后转 nested。
- NFCX 侧实现：`internal/keys/cloud.go` + keyscan 三档（内置 → 云字典限 N 把 → 扩展）+ `TimeBudget`；
  `app/cloudkeys.go` 运行时装载（`NFCX_CLOUD_KEYS` > 可执行文件旁 key.bin > `~/.config/nfcx/key.bin`）；
  键库面板有「云字典」区域（路径 / 加载 / 卸载 / 每轮上限）。不上传任何数据，不内置该字典。

## mfkey32 / mfkey32v2（2026-11-27，见 docs/notes/19-mfkey32-port.md）

- 上游 `proxmark3@74bcc8d` 的 `tools/mfc/card_reader/mfkey32{,v2}.c` 原样移植，SHA-256 入 `sources.lock`。
- `internal/attack/mfkey32.go` 解析 6 字（mfkey32）/ 7 字（mfkey32v2）或 `key=value` 形式的采样。
- `internal/workflow/mfkey32.go` 先离线求解，再用真卡认证，通过才写键库；UID 不匹配直接拒绝。
- UIKit：密钥库 →「采样解卡（mfkey32）」；CI 打包后跑上游向量，`make -C tools/staticnested verify` 也覆盖。
