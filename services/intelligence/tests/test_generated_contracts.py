from copy import deepcopy
from typing import Any

import pytest
from pydantic import ValidationError

from swift_lab_intelligence.generated.agent_task_completed import AgentTaskCompleted

ID = "0198a000-0000-7000-8000-000000000001"
MESSAGE: dict[str, Any] = {
    "id": ID,
    "type": "agent.task.completed",
    "schemaVersion": 1,
    "tenantId": ID,
    "occurredAt": "2026-01-05T09:00:00Z",
    "correlationId": ID,
    "data": {"actionId": ID, "status": "succeeded", "sources": [], "confidence": 0.9},
}


def test_valid_message_is_accepted() -> None:
    message = AgentTaskCompleted.model_validate(MESSAGE)
    assert message.data.confidence == 0.9


@pytest.mark.parametrize(
    ("section", "field", "value"),
    [
        ("", "type", "intake.job.completed"),
        ("", "schemaVersion", 2),
        ("", "tenantId", "not-an-id"),
        ("data", "confidence", 1.5),
        ("data", "amount", 5000),
    ],
)
def test_message_outside_the_contract_is_refused(section: str, field: str, value: object) -> None:
    message = deepcopy(MESSAGE)
    target = message[section] if section else message
    target[field] = value
    with pytest.raises(ValidationError):
        AgentTaskCompleted.model_validate(message)
