# nonce 距离过大（distance 65439）怎么处理

## 现象

mfoc 进入 nested 前置探测时反复打印：

```
Using sector 01 as an exploit sector
Sector: 0, type A, probe 0, distance 65439 .....
Sector: 0, type A, probe 1, distance 65439 .....
```

然后一直磨到 `No success, maybe you should increase the probes` 收场。

## distance 到底是什么

`mfoc.c` 里两处关键（上游 0.10.7 原样）：

```c
d->distances[m] = nonce_distance(Nt, NtLast);          // 相邻两次认证之间 PRNG 前进了多少步
printf("... probe %d, distance %d ", k, d.median);      // 打印的是中位数
...
NtProbe = prng_successor(Nt, d->median - d->tolerance);
for (m = d->median - d->tolerance; m <= d->median + d->tolerance; m += 2) { /* 猜候选密钥 */ }
```

即：**distance = 两次认证之间 tag nonce 推进的步数中位数**；nested 只在这条中位数 ±`-T`（默认 20，步长 2）的窗口里找答案。

- 正常 NXP 卡：几十到几百步，窗口覆盖抖动，nested 一次就中。
- `distance 65439`：卡片在两次认证间推进了 6.5 万步。窗口 `[65419, 65459]` 里预测出来的 nonce 与实际全不匹配，**nested 数学上不可能成功**。

## 为什么调 `-T` 没用

`-T` 只是把窗口半宽从 20 改大。窗口再宽也还是**围绕一个错误的中心**，只会把失败时间拉长。
同理 `-P`（probe 数）只是多采几次中位数，中位数本身就是 65439，采更多还是 65439。

## 根因分类

| 现象 | 根因 | 对策 |
|---|---|---|
| distance 恒定巨大（如 65439、65535） | 国产兼容卡 / 三代卡（FM11RF08S）的伪 PRNG，或静态 nonce | **Hardnested**（只需一对 (nt, ks)，不依赖距离模型）或 **static-nested 求解器** |
| distance 忽大忽小 | 读链路抖动（高波特率下 parity/framing 错帧） | 降回 115200 复测（`NFCX_PN532_BAUD=115200`） |
| 直接打印 `Card is not vulnerable to nested attack` | `validate_prng_nonce()` 判定 PRNG 不合法 | 同上，转 Hardnested |

注意：`Card is not vulnerable to nested attack` 是上游在距离**之前**的判定；能打印 distance 说明 PRNG 校验通过了，只是**步长不可用**，这时更应该直接上 Hardnested。

## NFCX 已经做的事

`internal/workflow/nonce_distance.go`：`NonceDistanceTracker` 监听 mfoc 的 `distance N` 输出，
连续两次超过阈值（默认 4096，可用 `NFCX_NONCE_DISTANCE_LIMIT` 覆盖）就判定 nested 不可行：

1. 取消 mfoc（`context.WithCancel`），不把它记成"攻击失败"；
2. 第 3/5 步标为 **skipped**，消息写明「nonce 距离中位数 X 远超嵌套搜索窗口」；
3. 流程继续走第 4/5 步 **Hardnested**，用手上已有的种子密钥。

两条路径都接了：单独 nested，以及 Darkside→mfoc 流水线（只看 `Engine == "mfoc"` 的行）。

## 立即手测（不改代码）

```bash
cd ~/.hermes/profiles/normal/cache/scratch/nfcx-art3
export LD_LIBRARY_PATH=$PWD/squash/usr/bin/runtime/linux-amd64
export LIBNFC_DEVICE=pn532_uart:/dev/ttyUSB0 LIBNFC_AUTO_SCAN=false

# 已知某扇区密钥（例：扇区 1 的 FFFFFFFFFFFF）时，直接 hardnested，不要等 nested 磨完
$LD_LIBRARY_PATH/mfoc-hardnested -h   # 看参数
```

静态 nonce 型卡（三代卡）则用仓库里的求解器，输入两对 (nt, ks)：

```bash
cd ~/data/hermes/project/nfcx-flutter
./tools/staticnested/out/staticnested_2nt <uid> <nt1> <ks1> <nt2> <ks2>
```

## 验证

```bash
cd ~/data/hermes/project/nfcx-flutter
go test ./internal/workflow/ -run "NonceDistance|AbandonsNested" -v
```

## 真机实测补充（2026-11-28，CH340 PN532 @115200）

| 观测 | 数值 |
|---|---|
| 单次**失败**认证耗时 | ~80 ms（12 次/秒）；连续不重选卡 56 ms（18 次/秒） |
| mfoc 一个 distance probe | ~15 s |
| mfoc 默认 20 probes | 300 s 才轮到 nested |
| `-P 3` 全程 | 64 s 后报 `No success` |
| `-P 8` 全程 | 140 s 后报 `No success` |

结论：卡片 nonce 距离稳定 64（PRNG 健康）时 nested 仍可能失败，这不是探测次数问题，
该卡属于必须 hardnested 的类型。NFCX 现在默认 `-P 3`（可用 `NFCX_MFOC_PROBES` 覆盖），
失败后按第 4 步自动转 hardnested，省掉 5 分钟空转。

另一个坑：**mfoc/libnfc 跑完会把 CH340 的 tty 留在坏状态**，下一次 open 报
`Serial port already claimed`。`stty -F /dev/ttyUSB0 115200 raw -echo` 100% 清掉（3/3 复现），
已接进 `internal/nfc/libnfc/uart_reset_linux.go`，每次打开前自动执行。
