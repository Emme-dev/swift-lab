from pathlib import Path

import pytest

from swift_lab_intelligence.generated.blueprint import Blueprint

FIXTURES = sorted(Path("fixtures/sops").glob("*.blueprint.json"))


def test_fixtures_are_present() -> None:
    assert FIXTURES


@pytest.mark.parametrize("path", FIXTURES, ids=lambda path: path.name)
def test_hand_made_blueprint_matches_the_contract(path: Path) -> None:
    blueprint = Blueprint.model_validate_json(path.read_text(encoding="utf-8"))
    assert blueprint.nodes
