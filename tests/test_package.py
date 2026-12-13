import mee


def test_version_matches_project_metadata() -> None:
    assert mee.__version__ == "0.1.0"
