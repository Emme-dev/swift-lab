"""Starts the service: python -m swift_lab_intelligence"""

import logging
import sys

import uvicorn

from swift_lab_intelligence.app import create_app
from swift_lab_intelligence.logs import configure_logs
from swift_lab_intelligence.settings import SettingsError, load_settings

logger = logging.getLogger(__name__)


def main() -> None:
    configure_logs()
    try:
        settings = load_settings()
    except SettingsError as error:
        logger.error("read settings", extra={"fields": {"error": str(error)}})
        sys.exit(1)
    uvicorn.run(
        create_app(settings),
        host=settings.host,
        port=settings.port,
        log_config=None,
        access_log=False,
    )


if __name__ == "__main__":
    main()
