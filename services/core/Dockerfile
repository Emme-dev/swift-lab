FROM golang:1.27.5-alpine AS dev
WORKDIR /workspace/services/core
COPY services/core/go.mod services/core/go.sum ./
RUN go mod download
RUN go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.29.0 \
    && go install -tags pgx5 github.com/golang-migrate/migrate/v4/cmd/migrate@v4.20.1
COPY services/core/ ./
COPY contracts/samples/ /workspace/contracts/samples/
COPY contracts/json-schema/ /workspace/contracts/json-schema/

FROM dev AS build
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/api ./cmd/operator

# Runs once before the service starts, as the owner of the tables.
FROM alpine:3.21 AS migrate
RUN apk add --no-cache ca-certificates
COPY --from=dev /go/bin/migrate /usr/local/bin/migrate
COPY services/core/migrations/ /migrations/
USER 65532:65532
CMD ["sh", "-c", ": \"${MIGRATION_DATABASE_URL:?Set MIGRATION_DATABASE_URL}\"; exec migrate -path /migrations -database \"$MIGRATION_DATABASE_URL\" up"]

FROM alpine:3.21 AS runtime
RUN apk add --no-cache ca-certificates wget
COPY --from=build /out/api /usr/local/bin/core
COPY --from=build /out/operator /usr/local/bin/operator
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/core"]
