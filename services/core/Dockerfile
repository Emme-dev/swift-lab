FROM golang:1.27.5-alpine AS dev
WORKDIR /workspace/services/core
COPY services/core/go.mod services/core/go.sum ./
RUN go mod download
RUN go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.29.0 \
    && go install github.com/golang-migrate/migrate/v4/cmd/migrate@v4.18.3
COPY services/core/ ./
COPY contracts/samples/ /workspace/contracts/samples/
COPY contracts/json-schema/ /workspace/contracts/json-schema/

FROM dev AS build
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/core ./cmd/api

FROM alpine:3.21 AS runtime
RUN apk add --no-cache ca-certificates wget
COPY --from=build /out/core /usr/local/bin/core
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/core"]
