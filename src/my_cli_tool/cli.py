"""my-cli-tool 命令行入口。"""

from __future__ import annotations

import click

from . import __version__


@click.group(context_settings={"help_option_names": ["-h", "--help"]})
@click.version_option(__version__, "-v", "--version", prog_name="my-cli-tool")
def main() -> None:
    """my-cli-tool：一个用 Python 编写的命令行工具脚手架。"""


@main.command()
@click.option("--name", "-n", default="world", show_default=True, help="要问候的名字。")
@click.option("--upper", is_flag=True, help="以大写形式输出。")
def greet(name: str, upper: bool) -> None:
    """打印一句问候。"""
    message = f"Hello, {name}!"
    click.echo(message.upper() if upper else message)


if __name__ == "__main__":
    main()
