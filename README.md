# MT SDK v2.0.0 · MT5 examples

**[Download the SDK from mtsdk.dev](https://mtsdk.dev/downloads)** · [API documentation](https://mtsdk.dev/docs) · [中文](README_ZH.md)

Connect to an MT5 account on Linux x64 or Windows x64 without a desktop terminal. The examples use the language bindings bundled with the SDK. They read account data and never submit orders.

**SDK packages are distributed exclusively through the official website.** This repository contains example source code only. For future versions, use the [download page](https://mtsdk.dev/downloads).

## Run an example

1. Sign in at [mtsdk.dev](https://mtsdk.dev), obtain a trial API key and download the ZIP for your OS. Each ZIP includes all languages.
2. Extract the archive and rename the folder containing `sdk/` and `bindings/` to `sdk-dist`. Place it next to `examples/` as shown below. Keep the entire package together.
3. Copy `examples/` to `local/` at the same level. Git ignores both `local/` and `sdk-dist/`. In your local copy, replace `Broker-Demo`, `12345678`, `YOUR_PASSWORD` and `YOUR_TRIAL_KEY` with your exact server name, numeric login, demo password and trial key. Keep credentials and compiled examples private.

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

Run the commands from the repository root. To check the Go runtime offline before entering credentials, run `go run . --version` inside `local/go`.

| Source | Requirements | Commands |
| --- | --- | --- |
| [Go](examples/go/main.go) | Go 1.23+ | `cd local/go` then `go run .` |
| [Python](examples/python/mt_trial_example.py) | Python 3.10+ | `python3 local/python/mt_trial_example.py` (Windows: `py -3 local/python/mt_trial_example.py`) |
| [C#](examples/csharp/Program.cs) | .NET 8 SDK | `dotnet run --project local/csharp` |
| [Node.js](examples/js/index.mjs) | Node.js 20+ | `npm install --prefix sdk-dist/bindings/node` then `node local/js/index.mjs` |
| [Rust](examples/rust/src/main.rs) | Rust and Cargo | `cargo run --manifest-path local/rust/Cargo.toml` |
| [C++](examples/cpp/main.cpp) · [C](examples/cpp/main.c) | CMake 3.16+, C/C++17 toolchain, json-c development package | `cmake -S local/cpp -B build` then `cmake --build build --config Release` |

Run `account` (C++) or `account_c` (C) from the build directory. Multi-config generators put executables in `build/Release/`.

## What to expect

The examples print equity, open position count and the number of deals in the past seven days. The minimal C example prints equity only. Go also shows historical order count and a sample deal's SL, TP and execution reason when available.

For more examples, see [the website](https://mtsdk.dev/examples) and the downloaded package's `examples/` directory. Use `sdk-dist/API.md` for request fields and `sdk-dist/ERRORS.md` for troubleshooting. Go uses a local module replacement, so keep the relative path in `go.mod` when moving the example.

## Related project and license

[mt5api-go](https://github.com/Redcker/mt5api-go) is an open-source Go client for MT5 WebTerminal.

The [MIT license](LICENSE) covers the example code. The native SDK binaries are proprietary.
