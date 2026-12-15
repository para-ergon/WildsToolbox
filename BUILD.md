# 构建与复验

Windows x64 发行版使用 Go 1.26.2。项目已包括离线数据、界面、Windows 图标资源及 CityHash 的 Go 源码。构建不需要前端包管理器或在线拉取游戏资源。

## 在 Windows 上构建

解压对应版本的 Source code (zip)，在包含 `go.mod` 的目录打开 PowerShell，使用 Go 1.26.2 或兼容的新版本执行以下命令。

```powershell
go version
.\build.ps1
```

脚本设置 `CGO_ENABLED=0`、`GOOS=windows`、`GOARCH=amd64`、`GOTOOLCHAIN=local` 和 `GOPROXY=off`。依次执行静态检查、测试与构建。成功后产物位于 `out\WildsToolbox.exe`，终端会打印 SHA-256。直接在本机运行可执行文件，服务只绑定回环地址。

## 不使用私人存档的验证

```powershell
go vet ./...
go test -count=1 -v ./...
node tools/check-review.cjs
node tools/check-review-ui.cjs
```

Go 测试使用公开的空白样本和合成数据。未指定私人样本时会跳过相关用例。后两项需要支持原生 `deflate-raw` 的 Node.js，建议使用 Node.js 24。它们分别检查离线复核页的数据解析与模拟界面逻辑，不会启动浏览器或联系 PS5。

## 在本地用自己的副本复验

1. 将完整解密 ZIP 复制到仓库之外的私人文件夹。
2. 将环境变量 `WILDS_SAMPLE` 设为该副本的绝对路径，运行 `go test -count=1 -v ./...`。如需保存测试输出，可将 `WILDS_PRIVATE_TEST_OUT` 设为仓库之外已存在的空目录。
3. 核对完毕后清除这两个环境变量。不要公开日志、个人存档或测试导出文件。
4. 可用 `tools/smoke.py` 检查专用本机服务会话。上游独立复读脚本为 `tools/original.cjs`，所需 WASM 的固定版本与摘要见 [中文说明第七节](./使用说明与验证.txt)。可选模块未打包。

## 资源维护

`data/` 和 `ui/` 的内容会编译进主程序。改动资源后请重新构建和测试。用 `tools/resources.py` 和 `tools/wardrobe.py` 追踪数据生成过程。固定版本及第三方许可见 [NOTICE.txt](./NOTICE.txt)。更新外观时要同时核对条目总数、共用条件、索引和写入差异。

关于实际完成的测试、待验证的主机行为和兼容性限制，参见 [使用说明与验证](./使用说明与验证.txt)。
