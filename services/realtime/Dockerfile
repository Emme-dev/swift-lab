FROM oven/bun:1.2.21-alpine AS base
WORKDIR /workspace/services/realtime
COPY services/realtime/package.json services/realtime/bun.lock ./
RUN bun install --frozen-lockfile

FROM base AS dev
COPY services/realtime/ ./

FROM oven/bun:1.2.21-alpine AS runtime
WORKDIR /workspace/services/realtime
COPY services/realtime/package.json services/realtime/bun.lock ./
RUN bun install --production --frozen-lockfile
COPY services/realtime/src ./src
EXPOSE 8082
CMD ["bun", "src/server.ts"]
