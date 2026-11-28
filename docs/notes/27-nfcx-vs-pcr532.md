# NFCX 与 PCR532 能力对比（2026-11-28 实测口径）

对比依据全部来自源码与真机测试，不引用推测。PCR532 一侧的数字来自对
`pcr532.apk`（12,027,903 B）+ `PN532CardReader.exe` 的全量反编译（见
`24-pcr532-full-decompile.md`）。

## 1. 逐项对照

| 能力 | PCR532 | NFCX 现状 | 结论 |
|---|---|---|---|
| 云字典（186 万把 key.bin） | `mfoc -m key.bin`，顺序扫 | `internal/keys/cloud.go` 加载同一份文件，命中即停 | 平 |
| 按 UID 查云端密钥 | `api.aec8.com` 每 1 秒返回 ~175 把 | `internal/keys/cloudapi.go` 同样协议 + 逐把真卡验证 | 平（实测该接口只是热门键抽样，见 `26-cloud-key-api.md`） |
| 判定卡型再选路 | `libpn53x_prng_check.so`：`testDarkside/testNested/testHardnested` | `internal/attack/nonceprobe.go`：真发 Crypto1 对话量 nonce 距离 | **NFCX 更细**：拿到实际 distance 数值（实测 54341），PCR532 只回 bool |
| Nested（标准） | 私有 `mf_enhanced_auth` + `-P/-T` | `mfoc -P/-T` + nonce 距离看门狗 | NFCX 多一层自动中止 |
| Static-nested（三代卡） | `mf_enhanced_auth_static` / `_s1` / `_s2` | 原语已具备（`transceive_bits` + Crypto1 + PRNG，全部对上 crapto1 向量），**攻击编排未接** | **缺** |
| Darkside | `mfcuk -C -R 0:A`（自家扩展语法） | `mfcuk -R 0 -s 10 -S 10`，6.7 次/秒 | 平 |
| Hardnested | `libhard.so`，结果内存回灌 mfoc | `mfoc-hardnested` + 结果回灌 | 平 |
| mfkey32 / v2 | 读卡器侧采样反推 | 已移植，向量自检通过（543 ms / 329 ms） | 平 |
| mfkey64 | 有 | 已移植（0.28 s 出键） | 平 |
| 卡模拟嗅探（EmulateTools） | `libemulate.so`，PN532 进 target 模式抓 nt/nr/ar | **无**（`grep Emulate` 0 命中） | **缺** |
| GPIO 打 125 kHz（ID/HID 卡） | `mf_writeid/mf_writehid/mf_writehexid` + `-g/-i/-r` | **无**（`grep 125k\|GPIO` 0 命中） | **缺** |
| 写 UID / CUID / UFUID | `-Z 1`、`-U true`、`-q 1 -k` 克隆 | `internal/attack/mfsetuid.go` + `WriteManufacturerBlock`（仅厂商块，需二次确认） | 部分 |
| 只读卡号 `-e 1` / 中国卡 ID `-I true` | 有 | 无 | 缺（影响小） |
| 私钥 `-j 1` / `-x classid` | 有 | 无（我们不做卡类闸门，按 ATQA/SAK 判） | 影响小 |
| 921600 波特率 | `SetSerialBaudRate` 补丁 | 已实现（先探后切、失败回滚） | 平 |
| 无人值守控制面 | 无 | `--mcp` + GUI 内 `127.0.0.1:7832` MCP 监听 | **NFCX 独有** |

## 2. 性能实测（同一块 CH340 PN532、同一张卡）

| 指标 | 数值 | 来源 |
|---|---|---|
| 失败认证 | **38.5 ms/次（26.0 次/秒）** | `tools/cloudkeys` 176 把 × 32 槽 = 5632 次 / 216.6 s |
| 早期同机测 | 82 ms（115200）/ 55 ms（921600） | `/tmp/probe2.c` 探针 |
| Darkside | 6.7 次/秒 | mfcuk 实跑 |
| 云端查询 | 0.7–0.9 s / 176 把 | 真机 |

认证吞吐比最初提升一倍以上，原因是去掉了逐次重选卡。

## 3. 还差什么（按价值排序）

1. **Static-nested 攻击编排**（三代卡）：底层三块拼图（裸帧收发、Crypto1、PRNG）已经
   逐位对齐 crapto1 并真机验证，剩下的是照 `mf_enhanced_auth_static_s1/_s2` 把采样流程
   串起来，喂给现成的 `staticnested_2nt` 求解器。
2. **卡模拟嗅探**：PN532 进 target 模式抓一次完整认证，再用 mfkey64 出键。这是绕开
   静态 nonce 的另一条路，且不需要第二台读卡器。
3. 写卡侧的 `-I/-U/-q/-Z/-e` 语义补齐（克隆、锁 UFUID、读 125k ID）。

前两项都能在没有额外硬件的前提下完成，且都建立在这次已打通的原语上。
