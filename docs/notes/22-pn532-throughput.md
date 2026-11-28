# PN532 吞吐与 Darkside 实测（2026-11-28）

## 单次认证耗时（CH340 + PN532 v1.6，1K 卡，失败认证）

| 配置 | 每次认证 | 速率 |
|---|---|---|
| 115200，每次重选卡 | 82 ms | 12/s |
| 115200，连续不重选 | 56 ms | 18/s |
| 115200，`NP_TIMEOUT_COM=30ms` | 82 ms | 12/s（该项无效） |
| **921600（host+chip）** | **55 ms** | **18.3/s** |
| 230400 / 460800 | — | `pn53x_check_communication error`（芯片切不过去） |

结论：串口提速能给约 1.6×；剩下的固定开销来自 PN532 每命令的 ACK 往返，
不是 RF 层，也不是可调的 termios 超时。

## 打通过程中踩的坑（都已修）

1. **libnfc 的 uart 速度 switch 只到 460800** → 补丁 `0007` 加 B921600/B1000000/B1152000。
2. **芯片 divider 跨 download-mode reset 保留**：一次失败的切换会让读卡器停在
   921600，之后用 115200 打开就报 `Frame preamble+start code mismatch`（表现为整机不可用）。
   补丁 `0008` 改成：先用请求速率探一下 host，不通再发 SetSerialBaudRate，
   仍然不通就把芯片切回 115200，保证不会把读卡器锁死。
3. **libnfc 跑完不还原 tty** → 下一次 open 报 `Serial port already claimed`。
   `internal/nfc/libnfc/uart_reset_linux.go` 在每次 open 前执行
   `stty -F <port> 115200 raw -echo`（实测 3/3 复现 + 3/3 修复）。
   注意：C 层 `cfmakeraw + tcsetattr` 无效，只有走 stty 才有效。
4. **Darkside 命令行是错的**：stock mfcuk 0.3.8 不接受 `-R 0:A`（那是 PCR532 分支的扩展），
   我们原来传的就是这个，等于 darkside 从来没真正跑起来过。现已改成
   `-C -R 0 -s 10 -S 10 -v 2`；`-s/-S` 从默认 250 ms 降到 10 ms，实测
   **1.1 次/秒 → 6.7 次/秒**。

## 默认值

- `NFCX_PN532_BAUD` 不设时默认 `921600`；设空字符串强制回 115200。
- `NFCX_MFOC_PROBES` 默认 3（mfoc nested 前置探针数）。
- 云字典 300 把 / 2 槽 / 90 秒。
