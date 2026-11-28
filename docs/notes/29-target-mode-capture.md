# 卡模拟（target 模式）抓包：补齐最后一块

## 为什么要做

读卡器侧永远看不到「自己没有的密钥」对应的 keystream，所以三代卡闭环一直缺一环。
卡侧视角才有：真实读卡器向模拟卡发认证时，它的加密 nonce 就直接落在总线上。
PCR532 的 `libemulate.so` + `EmuPN53XConsoleActivity` 就是干这个。

## 实现

| 层 | 内容 |
|---|---|
| C shim | `nfcx_target_init` / `nfcx_target_send` / `nfcx_target_receive`，包 `nfc_target_init`/`nfc_target_send_bytes`/`nfc_target_receive_bytes`；初始化前把 CRC/parity/framing 恢复成库默认值 |
| Go 能力 | `nfc.TargetCard{TargetInit, TargetReceive, TargetSend}`，独立于 `Reader`；`libnfc.Reader` 实现；stub 构建返回 `ErrUnsupported` |
| 业务 | `workflow.TargetCaptureService`：进 target 模式 → 收 `0x60/0x61` → 回自己的 nonce → 收 8 字节挑战 → 记录 `(uid, nt, nr_enc, ar_enc)` |
| 出键 | 每条 trace 直接喂 `mfkey32`（`tools/targetcapture` 已接），一条 trace 一把密钥 |
| 命令行 | `tools/targetcapture -uid 608AC3A1 -wanted 2 -timeout 30s` |

超时语义：`nfc_target_init` 返回 `NFC_ETIMEOUT`（-6）表示「仿真生效但整个窗口没读卡器来选我们」，
按正常空结果处理，不算错误。

## 真机结果（CH340 PN532，115200）

```
$ /tmp/targetcapture -uid 608AC3A1 -wanted 1 -timeout 8s
verdict: 仿真期间没有读卡器发起认证
```

含义：PN532 **成功进入 target 模式**（否则会是 `target init returned <code>` 的 I/O 错误），
窗口内没有第二个读卡器来认证。要抓到完整认证，必须有另一台读卡器/门禁对着它认证——
这正是 mfkey32 的成立条件（trace 必须来自一次真实的 reader→card 交换）。

## 单元验证（不依赖第二台设备）

- `TestTargetCaptureRecordsOneAuthentication`：模拟一条完整认证（命令→nonce→挑战），
  断言记录到 `nr_enc/ar_enc/block/keyType`，且卡侧确实发出了自己的 nonce。
- `TestTargetCaptureReportsNobodyAuthenticating`：没人来时不报错，给出可读结论。
- `TestReaderTargetModeDrivesTheEmulatedCard`：驱动层三方法按序工作。

## 结论

- 三代卡「卡侧抓取」能力已就位：硬件支持（PN532 进 target 模式已验证）、
  软件链路（抓包 → mfkey32）已接、离线行为有测试覆盖。
- 端到端要真出密钥，还需要一台会发起认证的读卡器（门禁/另一读卡器），这是外部条件，
  不是代码缺口。
