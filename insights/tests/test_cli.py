import pytest

from insights.cli import main


def test_no_command_shows_the_help(capsys: pytest.CaptureFixture[str]) -> None:
    assert main([]) == 0
    assert "usage: insights" in capsys.readouterr().out


def test_unknown_option_is_an_error() -> None:
    with pytest.raises(SystemExit) as stop:
        main(["--unknown"])
    assert stop.value.code == 2
