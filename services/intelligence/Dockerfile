FROM python:3.12-slim AS base
WORKDIR /workspace/services/intelligence
ENV PYTHONPATH=/workspace/services/intelligence/src
COPY services/intelligence/requirements.txt ./
RUN pip install --no-cache-dir --no-deps --require-hashes -r requirements.txt && pip check
COPY services/intelligence/pyproject.toml ./
COPY services/intelligence/src ./src

FROM base AS dev
COPY services/intelligence/requirements-dev.txt ./
RUN pip install --no-cache-dir --no-deps --require-hashes -r requirements-dev.txt && pip check
COPY services/intelligence/tests ./tests
COPY services/intelligence/alembic.ini ./
COPY services/intelligence/migrations ./migrations
COPY tests/fixtures/sops ./fixtures/sops
COPY contracts/samples/ /workspace/contracts/samples/

# Runs once before the service starts, as the owner of the tables.
FROM base AS migrate
COPY services/intelligence/alembic.ini ./
COPY services/intelligence/migrations ./migrations
USER 10001:10001
CMD ["alembic", "upgrade", "head"]

FROM base AS runtime
USER 10001:10001
EXPOSE 8000
CMD ["python", "-m", "swift_lab_intelligence"]
