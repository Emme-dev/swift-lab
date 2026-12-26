FROM golang:1.27.5-alpine AS dev
WORKDIR /workspace/services/payments
RUN apk add --no-cache git
COPY services/payments/go.mod services/payments/go.sum ./
RUN go mod download
RUN go install -tags pgx5 github.com/golang-migrate/migrate/v4/cmd/migrate@v4.20.1
COPY services/payments/ ./

FROM dev AS build
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/payments ./cmd/api

# Runs once before the service starts, as the owner of the tables.
FROM alpine:3.21 AS migrate
RUN apk add --no-cache ca-certificates
COPY --from=dev /go/bin/migrate /usr/local/bin/migrate
COPY services/payments/migrations/ /migrations/
USER 65532:65532
CMD ["sh", "-c", ": \"${MIGRATION_DATABASE_URL:?Set MIGRATION_DATABASE_URL}\"; exec migrate -path /migrations -database \"$MIGRATION_DATABASE_URL\" up"]

FROM alpine:3.21 AS runtime
RUN apk add --no-cache ca-certificates wget
COPY --from=build /out/payments /usr/local/bin/payments
USER 65532:65532
EXPOSE 8081
ENTRYPOINT ["/usr/local/bin/payments"]
