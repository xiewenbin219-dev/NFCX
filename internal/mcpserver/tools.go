package mcpserver

import "encoding/json"

// toolDefinitions describes every operation the server exposes. Schemas stay
// permissive on purpose: an agent should be able to call with partial arguments
// and get a clear error rather than a validation wall.
func toolDefinitions() []map[string]any {
	return []map[string]any{
		{
			"name":        "nfcx_status",
			"description": "当前状态：设备/连接/卡片/密钥数、云字典、引擎可用性、事件游标。任何操作前先调这个。",
			"inputSchema": object(map[string]any{}),
		},
		{
			"name":        "nfcx_devices",
			"description": "枚举读卡器（相当于界面里的刷新设备）。",
			"inputSchema": object(map[string]any{}),
		},
		{
			"name":        "nfcx_connect",
			"description": "连接指定读卡器，例如 pn532_uart:/dev/ttyUSB0（可选 :921600 指定波特率）。",
			"inputSchema": object(map[string]any{
				"connString": map[string]any{"type": "string", "description": "libnfc 连接串"},
			}, "connString"),
		},
		{
			"name":        "nfcx_scan_keys",
			"description": "用字典扫描卡片密钥（内置 → 云字典前 N 把 → 扩展），命中即停。返回全部事件。",
			"inputSchema": object(map[string]any{
				"cloudTop":      map[string]any{"type": "integer", "description": "云字典每轮最多试多少把，默认 300"},
				"cloudSlots":    map[string]any{"type": "integer", "description": "云字典最多走几个槽位，默认 2（命中一把就转 Nested）"},
				"budgetSeconds": map[string]any{"type": "integer", "description": "字典扫描时间预算秒数，默认 90"},
				"skipExtended":  map[string]any{"type": "boolean", "description": "跳过扩展字典"},
				"discardDirty":  map[string]any{"type": "boolean"},
			}),
		},
		{
			"name":        "nfcx_recover_keys",
			"description": "五步全自动恢复：常见密钥 → Darkside（按需）→ Nested → Hardnested（按需）→ 读取验证。nonce 距离异常时自动跳过 Nested 转 Hardnested。",
			"inputSchema": object(map[string]any{
				"discardDirty": map[string]any{"type": "boolean"},
			}),
		},
		{
			"name":        "nfcx_read_card",
			"description": "读取整卡到工作台（需要已获得密钥）。",
			"inputSchema": object(map[string]any{}),
		},
		{
			"name":        "nfcx_keys_list",
			"description": "列出密钥库全部条目。",
			"inputSchema": object(map[string]any{}),
		},
		{
			"name":        "nfcx_keys_add",
			"description": "向密钥库添加一把密钥（12 位十六进制）。",
			"inputSchema": object(map[string]any{
				"value": map[string]any{"type": "string", "description": "12 位 hex，例如 FFFFFFFFFFFF"},
			}, "value"),
		},
		{
			"name":        "nfcx_cloud_dictionary",
			"description": "查看/设置云字典：路径、每轮上限、时间预算。不带参数即为查看。",
			"inputSchema": object(map[string]any{
				"path":          map[string]any{"type": "string", "description": "key.bin 路径，空字符串表示卸载"},
				"limit":         map[string]any{"type": "integer"},
				"slots":         map[string]any{"type": "integer", "description": "云字典最多走几个槽位"},
				"budgetSeconds": map[string]any{"type": "integer"},
			}),
		},
		{
			"name":        "nfcx_mfkey32",
			"description": "用认证采样离线反推密钥（5 段=mfkey64，6 段=mfkey32，7 段=mfkey32v2），有卡时自动验证后入库。",
			"inputSchema": object(map[string]any{
				"trace":      map[string]any{"type": "string", "description": "如 uid nt nr0 ar0 nr1 ar1 或 7 段形式"},
				"sector":     map[string]any{"type": "integer"},
				"keyType":    map[string]any{"type": "string", "description": "A 或 B"},
				"skipVerify": map[string]any{"type": "boolean"},
			}, "trace"),
		},
		{
			"name":        "nfcx_static_nested",
			"description": "静态 nonce 求解（uid nt1 ks1 nt2 ks2），结果必须通过真卡认证才入库。",
			"inputSchema": object(map[string]any{
				"nonces":  map[string]any{"type": "string"},
				"sector":  map[string]any{"type": "integer"},
				"keyType": map[string]any{"type": "string"},
			}, "nonces"),
		},
		{
			"name":        "nfcx_diagnostics",
			"description": "诊断报告：libnfc、各引擎、manifest 校验状态。",
			"inputSchema": object(map[string]any{}),
		},
		{
			"name":        "nfcx_log",
			"description": "取回服务发出的全部原始事件（含引擎 stdout/stderr 行、步骤消息）。配合 since 游标增量拉取。",
			"inputSchema": object(map[string]any{
				"since": map[string]any{"type": "integer", "description": "上次返回的 nextSeq"},
				"limit": map[string]any{"type": "integer", "description": "最多返回多少条"},
			}),
		},
		{
			"name":        "nfcx_cancel",
			"description": "取消正在运行的任务。",
			"inputSchema": object(map[string]any{
				"taskId": map[string]any{"type": "string"},
			}, "taskId"),
		},
	}
}

func object(properties map[string]any, required ...string) map[string]any {
	schema := map[string]any{"type": "object", "properties": properties}
	if len(required) != 0 {
		schema["required"] = required
	}
	return schema
}

var _ = json.Marshal
