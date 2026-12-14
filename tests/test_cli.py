from click.testing import CliRunner

from my_cli_tool.cli import main


def test_greet_default():
    result = CliRunner().invoke(main, ["greet"])
    assert result.exit_code == 0
    assert result.output.strip() == "Hello, world!"


def test_greet_with_name_upper():
    result = CliRunner().invoke(main, ["greet", "--name", "Alice", "--upper"])
    assert result.exit_code == 0
    assert result.output.strip() == "HELLO, ALICE!"


def test_version():
    result = CliRunner().invoke(main, ["--version"])
    assert result.exit_code == 0
    assert "0.1.0" in result.output
