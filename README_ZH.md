# MT SDK v2.0.0 · MT5 调用示例

**[前往官网下载 SDK](https://mtsdk.dev/downloads)** · [API 文档](https://mtsdk.dev/zh/docs) · [English](README.md)

在 Linux x64 或 Windows x64 上直接连接 MT5 账户，无需安装桌面交易终端。示例直接导入 SDK 随附的语言封装，仅读取数据，不会自动下单。

**SDK 安装包仅通过官网发布。** 本仓库只提供示例源码，后续版本请前往[官网下载页](https://mtsdk.dev/downloads)获取。

## 运行示例

1. 登录 [mtsdk.dev](https://mtsdk.dev)，获取试用 API 密钥，下载对应操作系统的 ZIP。每个平台的压缩包都包含全部语言封装。
2. 解压后，将直接包含 `sdk/` 和 `bindings/` 的文件夹重命名为 `sdk-dist`，放在仓库的 `examples/` 旁边。请保留完整目录结构。
3. 将 `examples/` 复制为同级的 `local/` 文件夹。Git 会忽略 `local/` 和 `sdk-dist/`。在本地副本中，将 `Broker-Demo`、`12345678`、`YOUR_PASSWORD` 和 `YOUR_TRIAL_KEY` 分别替换为准确的服务器名称、数字账号、模拟账户密码和试用密钥。请勿分享填入凭据后的源码或编译产物。

```text
mt5-sdk/
├── examples/
├── local/
└── sdk-dist/
    ├── bindings/
    ├── sdk/
    │   └── native/
    └── API.md
```

以下命令从仓库根目录执行。如需在填写账号前离线检查 Go 运行库，可先进入 `local/go` 运行 `go run . --version`。

| 示例源码 | 依赖 | 运行命令 |
| --- | --- | --- |
| [Go](examples/go/main.go) | Go 1.23+ | 进入 `local/go` 后执行 `go run .` |
| [Python](examples/python/mt_trial_example.py) | Python 3.10+ | `python3 local/python/mt_trial_example.py`，Windows 可用 `py -3 local/python/mt_trial_example.py` |
| [C#](examples/csharp/Program.cs) | .NET 8 SDK | `dotnet run --project local/csharp` |
| [Node.js](examples/js/index.mjs) | Node.js 20+ | 先执行 `npm install --prefix sdk-dist/bindings/node`，再执行 `node local/js/index.mjs` |
| [Rust](examples/rust/src/main.rs) | Rust 和 Cargo | `cargo run --manifest-path local/rust/Cargo.toml` |
| [C++](examples/cpp/main.cpp) · [C](examples/cpp/main.c) | CMake 3.16+、支持 C++17 的 C/C++ 工具链、json-c 开发包 | 先执行 `cmake -S local/cpp -B build`，再执行 `cmake --build build --config Release` |

编译后，从构建目录运行 C++ 示例 `account` 或 C 示例 `account_c`。使用多配置生成器时，可执行文件位于 `build/Release/`。

## 运行结果

示例输出账户净值、当前持仓数和最近七天的成交笔数。精简的 C 示例仅输出净值。Go 示例还会显示历史订单数，如有成交记录，还会输出一笔成交的止损、止盈和成交原因。

更多示例见[官网示例页](https://mtsdk.dev/zh/examples)和下载包内的 `examples/`。请求字段见 `sdk-dist/API.md`，错误处理见 `sdk-dist/ERRORS.md`。Go 通过本地模块引用 SDK，移动示例时请同步调整 `go.mod` 里的相对路径。

## 相关项目与许可

[mt5api-go](https://github.com/Redcker/mt5api-go) 是适用于 MT5 WebTerminal 的开源 Go 客户端。

示例代码采用 [MIT 许可](LICENSE)，SDK 原生动态库为专有软件。
