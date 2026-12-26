# Every code generator, with pinned versions. Built and run by contracts/scripts/generate.mjs.
FROM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS go-tools
RUN CGO_ENABLED=0 go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.9.0

FROM node:22-slim@sha256:c88745c2d38bc82ba20d2bdfdb18423b1d2b8968dbcfc6dbae140044ed14b31e AS node-tools
WORKDIR /generator
COPY package.json package-lock.json ./
RUN npm ci --ignore-scripts --no-audit --no-fund

FROM python:3.12-slim@sha256:df5f432ededef71dda688441d1e57f631b2427541ac6cce5cf65da41745d3f76
# oapi-codegen formats its output with the go command.
COPY --from=go-tools /usr/local/go /usr/local/go
COPY --from=go-tools /go/bin/oapi-codegen /usr/local/bin/
COPY --from=node-tools /usr/local/bin/node /usr/local/bin/node
WORKDIR /generator
COPY requirements.txt ./
RUN pip install --no-cache-dir --require-hashes -r requirements.txt
COPY --from=node-tools /generator/node_modules ./node_modules
COPY . .
ENV PATH=/usr/local/go/bin:$PATH GOTOOLCHAIN=local GOPROXY=off
ENV HOME=/tmp PYTHONHASHSEED=0 PYTHONDONTWRITEBYTECODE=1 LC_ALL=C.UTF-8 TZ=UTC
ENTRYPOINT ["node", "/generator/run.mjs"]
