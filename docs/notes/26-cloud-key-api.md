# PCR532 云端解卡（按 UID 查询密钥）的移植与实测

## 协议（逆向自 `NewConsoleActivity.java:1146`）

```
POST http://api.aec8.com:88/index.php
Content-Type: application/x-www-form-urlencoded

appid=VMkkVJSatj6RLDUs4cgFhUI2kSeNtBVb
stime=<unix 秒>
nonce=<0..99998 随机>
sign=md5( md5(nonce+2512) + appid + stime )     # 大写十六进制，无连字符
userid=01
content=Key
data=<UID 大写十六进制>
```

返回体是换行分隔的 12 位十六进制密钥。App 把它们追加到 `history.key.txt` 后交给
`mfoc -f <keyfile>` 读卡。

## NFCX 的实现

| 位置 | 作用 |
|---|---|
| `internal/keys/cloudapi.go` | `CloudAPI.LookupKeys(ctx, uid)`：按上面公式签名、POST、按行解析并去重 |
| `internal/workflow/cloud_keys.go` | `CloudKeyService`：带 20s 超时调用，输出可直接喂给扫描的字典 |
| `internal/workflow/key_recovery.go` | 第 1 步**开始前**先查云端；返回的密钥进入 `KeyScanRequest.CloudKeys`，`CloudLimit` 设为返回条数 |
| `internal/keys/cloud.go` | `NewCloudKeysFromList`：内存字典，不落临时文件 |
| `tools/cloudkeys` | 命令行：查云端 + 用真卡逐把验证 |

规则：**云端返回的密钥必须用这张卡认证通过才算数**，与 mfkey32 / staticnested 的做法一致。

配置（`app/service.go:cloudAPIFromEnvironment`）：

```
NFCX_CLOUD_API=off                       # 关闭
NFCX_CLOUD_API_ENDPOINT=<url>            # 换服务
NFCX_CLOUD_API_APPID=<id>                # 换 appid
```

## 实测（2026-11-28，CH340 PN532 @115200）

服务端可达、协议正确：

```
uid=608ac3a1  keys=175  0.7s
uid=aea0ee80  keys=176  0.9s
uid=bd99221a  keys=176  0.8s
```

但真卡验证结果是 0 命中：

```
$ go run -tags libnfc ./tools/cloudkeys
card: bd99221a  atqa=0004 sak=08
cloud: 176 candidates in 0.8s
verified 0 key/sector pairs in 216.6s (candidates=176, sectors=16)
verdict: 云端没有这张卡的密钥，需要走字典/攻击流程
```

**关键结论**：三个不同 UID（含一个纯造的值 `aea0ee80`）返回条数几乎一致（175/176/176）但内容各不相同，
说明这个接口返回的是**通用热门密钥抽样**，不是按卡检索的数据库。所以我们那张卡被 PCR532 解出来，
靠的是本地 `key.bin`（1,862,298 把）的顺序扫描，而不是云端命中——这与 mfoc 自己打印的
「The total number of keys is %d, which is expected to take a long time」完全吻合。

据此 NFCX 的默认策略保持不变：云端只当「一次便宜的前置尝试」（约 1 秒 + 176×32 次认证），
不命中立刻回到本地字典与攻击流程。

## 验证方法

```bash
cd /home/xwb/data/hermes/project/nfcx-flutter
go test ./internal/keys/ -run Cloud -v           # 签名/请求体/解析/错误处理
go test ./internal/workflow/ -run CloudKeys -v   # 云端密钥进入扫描、失败不影响流程
go run -tags libnfc ./tools/cloudkeys            # 真机：查询 + 逐把验证
```
