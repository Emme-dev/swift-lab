import json
from pathlib import Path
from typing import Any

import pytest
from pydantic import BaseModel, ValidationError

from swift_lab_intelligence.generated.agent_task_requested import AgentTaskRequested
from swift_lab_intelligence.generated.blueprint import Blueprint
from swift_lab_intelligence.generated.envelope import MessageEnvelope

SAMPLES = Path("/workspace/contracts/samples")


@pytest.mark.parametrize(
    ("name", "model"),
    [
        ("blueprint-order-to-cash", Blueprint),
        ("message-agent-task-requested", MessageEnvelope),
        ("message-agent-task-requested", AgentTaskRequested),
        ("message-notify-user", MessageEnvelope),
    ],
)
def test_sample_matches_the_contract(name: str, model: type[BaseModel]) -> None:
    sample: dict[str, Any] = json.loads((SAMPLES / f"{name}.json").read_text(encoding="utf-8"))
    model.model_validate(sample)
    with pytest.raises(ValidationError):
        model.model_validate({**sample, "unexpected": True})
