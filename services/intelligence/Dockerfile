FROM python:3.12-slim AS base
WORKDIR /workspace/services/intelligence
COPY services/intelligence/pyproject.toml ./
COPY services/intelligence/src ./src
RUN pip install --no-cache-dir .

FROM base AS dev
RUN pip install --no-cache-dir '.[dev]'
COPY services/intelligence/tests ./tests
COPY tests/fixtures/sops ./fixtures/sops

FROM base AS runtime
USER 10001:10001
EXPOSE 8000
CMD ["uvicorn", "swift_lab_intelligence.app:app", "--host", "0.0.0.0", "--port", "8000"]
