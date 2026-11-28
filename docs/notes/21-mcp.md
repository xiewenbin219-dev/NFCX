# NFCX MCP 服务器（让 AI 直接操作读卡器）

`NFCX --mcp` 走 stdio MCP（JSON-RPC 2.0，换行分隔），不启动 GUI。
它复用和界面完全相同的 `app.Service`，所以能力一致；服务发出的**每个事件**（步骤消息、引擎 stdout/stderr 行）都被 Collector 存下来，用 `nfcx_log` 可以按游标增量取回。

## 启动

```bash
# AppImage（自带 libnfc/mfoc/mfcuk/hardnested/staticnested/mfkey32）
./NFCX-0.1.0-dev-linux-amd64.AppImage --appimage-extract-and-run --mcp

# 或本机构建（无 libnfc 时引擎不可用，其余工具照常）
go build -o nfcx-mcp . && ./nfcx-mcp --mcp
```

客户端配置（Claude Desktop / Cursor 之类）示例：

```json
{
  "mcpServers": {
    "nfcx": {
      "command": "/path/to/NFCX-0.1.0-dev-linux-amd64.AppImage",
      "args": ["--appimage-extract-and-run", "--mcp"]
    }
  }
}
```

## 工具清单

| 工具 | 作用 |
|---|---|
| `nfcx_status` | 设备/连接/卡片/密钥数、云字典状态、引擎可用性、事件游标 |
| `nfcx_devices` | 枚举读卡器 |
| `nfcx_connect` | 连接，如 `pn532_uart:/dev/ttyUSB0:921600` |
| `nfcx_scan_keys` | 字典扫描（`cloudTop` / `budgetSeconds` / `skipExtended`） |
| `nfcx_recover_keys` | 五步全自动（Darkside → Nested → Hardnested，含 nonce 距离看门狗） |
| `nfcx_read_card` | 读整卡到工作台 |
| `nfcx_keys_list` / `nfcx_keys_add` | 密钥库读写 |
| `nfcx_cloud_dictionary` | 查看/设置云字典路径、上限、时间预算 |
| `nfcx_mfkey32` | 读卡器侧采样离线反推（6 段经典 / 7 段 v2），有卡自动验证入库 |
| `nfcx_static_nested` | 静态 nonce 求解（uid nt1 ks1 nt2 ks2） |
| `nfcx_diagnostics` | libnfc / 引擎 / manifest 校验 |
| `nfcx_log` | 取回全部原始输出（`since` 游标 + `limit`） |
| `nfcx_cancel` | 取消任务 |

任务型工具（scan/recover/read）会**阻塞到任务结束**并把期间所有事件一起返回，所以 AI 不需要轮询。

## 手工冒烟

```bash
printf '%s\n' \
 '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' \
 '{"jsonrpc":"2.0","id":2,"method":"tools/list"}' \
 '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"nfcx_status","arguments":{}}}' \
 | ./nfcx-mcp --mcp
```

期望：三行 JSON，`id:3` 的 `content[0].text` 里能看到 `cloudDictionary.keys` 与 `engines.*.available`。

## 设计约束

- 只读性：不新增任何会写卡的动作，写卡仍需 GUI 的预检流程。
- 不联网：云字典只读本地文件（`NFCX_CLOUD_KEYS` / `~/.config/NFCX/key.bin`），不上传任何数据。
- 事件缓冲有上限（20000 条），超出滚动丢弃，`nfcx_log` 的游标仍然单调。
