# my-cli-tool

一个用 Python 编写的命令行工具脚手架，基于 [click](https://click.palletsprojects.com/)，通过 `pip` 安装后即可在终端直接调用。

## 安装

```bash
pip install git+https://github.com/luckyboycott/my-cli-tool.git
```

本地开发（可编辑安装 + 测试依赖）：

```bash
python -m venv .venv
source .venv/bin/activate      # Windows: .venv\Scripts\activate
pip install -e ".[dev]"
```

## 使用

```bash
my-cli-tool greet
my-cli-tool greet --name Alice
my-cli-tool greet --name Alice --upper
my-cli-tool --version
my-cli-tool --help
```

## 测试

```bash
pytest
```

## 项目结构

```
.
├── pyproject.toml        # 依赖、入口点、构建配置
├── src/my_cli_tool/
│   ├── __init__.py       # 版本号
│   └── cli.py            # 命令定义
├── tests/test_cli.py
└── README.md
```

## 发布到 PyPI

```bash
pip install build twine
python -m build
twine upload dist/*
```
