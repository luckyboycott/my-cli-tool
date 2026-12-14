# my-cli-tool

一个用 Go 编写的命令行工具脚手架，单二进制分发，无运行时依赖。

## 安装

从源码安装（需要 Go 1.22+）：

```bash
go install github.com/luckyboycott/my-cli-tool@latest
```

或本地构建：

```bash
make build      # 产物在 bin/my-cli-tool
```

## 使用

```bash
my-cli-tool greet --name Alice
my-cli-tool greet --name Alice --upper
my-cli-tool version
my-cli-tool help
```

## 项目结构

```
.
├── main.go        # 入口与命令分发
├── go.mod
├── Makefile       # build / run / test / dist
└── .gitignore
```

## 构建多平台二进制

```bash
make dist
```

生成 linux/amd64、darwin/arm64、windows/amd64 三个平台的产物，放在 `dist/` 下，可直接作为 GitHub Releases 附件分发。
