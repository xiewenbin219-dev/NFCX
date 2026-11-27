# PN532 UART 速率：为什么原版 libnfc 快不起来

日期：2026-11-27

## 结论

`nfc_open()` 只把 connstring 里的速度应用到**主机串口**（`uart_set_speed`），从不下发
`SetSerialBaudRate`（0x10）。PN532 自己的 UART 分频器因此永远停在 115200，无论
connstring 写多少。

- 证据：`libnfc-1.8.0/libnfc/drivers/pn532_uart.c:241` 只有 `uart_set_speed(sp, ndd.speed)`；
  同一文件 `:51` 定义 `PN532_UART_DEFAULT_SPEED 115200`；全仓 `SetSerialBaudRate`
  只出现在 `chips/pn53x-internal.h` 的命令枚举里，没有任何调用点。
- `libnfc/buses/uart.c` 在 1.8.0 与当前 master **完全相同**（`diff` 无输出），
  所以 Linux 侧没有可直接 cherry-pick 的上游修复。
- 对照：PCR532 的 `libnfc.so` 里有 `SetSerialBaudRate` 符号和
  `[!] UART error while setting baudrate` 文案，说明它打了速率切换补丁。

## NFCX 的改动

`third_party/libnfc/patches/0006-pn532-uart-apply-configured-baudrate.patch`：

- `chips/pn53x.c` 新增 `pn53x_set_serial_baudrate(pnd, speed)`：把 9600…1152000 映射成
  PN532 的 0…8 分频码，用 `pn53x_transceive` 发出 `10 <code>`。
- `drivers/pn532_uart.c`：连接后若 connstring 带了非默认速度，先在该速度下发命令，
  再把主机串口切过去，等 20 ms 后重跑 `pn53x_check_communication`。
- 完全 opt-in：不带速度的 connstring 行为不变。

另外 `libnfc/Makefile.am` / `Makefile.in` 的 `-export-symbols-regex` 是导出白名单，
只放行 `^nfc_|^iso14443a_|^iso14443b_|^str_nfc_|pn53x_transceive|…`。新入口不在白名单里会
被 autotools 构建藏掉（cmake 构建不受影响，所以本地 cmake 能过、CI 报缺失——第一次
CI 就是这么挂的）。补丁因此同时改这两个文件；release tarball 自带预生成的
`Makefile.in`，两个都得改。

已验证：补丁按 `series` 顺序在纯净 1.8.0 源码上 `patch --dry-run` 全部通过；
cmake 构建后的 `libnfc.so` 导出 `pn53x_set_serial_baudrate`。

## 用法

```bash
# 环境变量只在枚举 pn532_uart 设备时追加速度段
export NFCX_PN532_BAUD=921600
```

生效后 connstring 形如 `pn532_uart:/dev/ttyUSB0:921600`。支持的取值：
`230400`、`460800`、`921600`、`1152000`。connstring 里已显式写速度时以它为准。

## 未验证的部分

真机未测：本机没有接 PN532。CH340 类转接芯片在 921600 下通常可用，
1152000 需要确认模块与线材质量；如果连接失败，libnfc 会在
`nfc_open` 阶段返回错误并给出 `pn53x_check_communication failed at <speed> baud`。
