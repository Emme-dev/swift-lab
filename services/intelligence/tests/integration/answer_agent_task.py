"""Answers one synthetic agent task over NATS. Started by "npm run test:stack"."""

import asyncio
from datetime import UTC, datetime
from uuid import uuid4

from swift_lab_intelligence.app import connect_nats
from swift_lab_intelligence.generated.agent_task_completed import AgentTaskCompleted
from swift_lab_intelligence.generated.agent_task_requested import AgentTaskRequested
from swift_lab_intelligence.settings import load_settings


async def main() -> None:
    client = await connect_nats(load_settings())
    subscription = await client.subscribe("agent.task.requested")
    await client.flush()
    print("listening", flush=True)

    message = await subscription.next_msg(timeout=300)
    request = AgentTaskRequested.model_validate_json(message.data)
    answer = AgentTaskCompleted.model_validate(
        {
            "id": uuid4(),
            "type": "agent.task.completed",
            "schemaVersion": 1,
            "tenantId": request.tenantId,
            "occurredAt": datetime.now(UTC),
            "correlationId": request.correlationId,
            "data": {
                "actionId": request.data.actionId,
                "status": "succeeded",
                "output": {"text": "SYNTHETIC reply"},
                "reasoningSummary": "SYNTHETIC summary",
                "sources": [],
                "confidence": 0.9,
            },
        }
    )
    body = answer.model_dump_json(exclude_none=True).encode()
    await client.publish("agent.task.completed", body)
    await client.drain()


asyncio.run(main())
