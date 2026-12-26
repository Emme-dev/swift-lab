FROM golang:1.27.5-alpine AS dev
WORKDIR /workspace/services/payments
RUN apk add --no-cache git
COPY services/payments/go.mod services/payments/go.sum ./
RUN go mod download
COPY services/payments/ ./

FROM dev AS build
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/payments ./cmd/api

FROM alpine:3.21 AS runtime
RUN apk add --no-cache ca-certificates wget
COPY --from=build /out/payments /usr/local/bin/payments
USER 65532:65532
EXPOSE 8081
ENTRYPOINT ["/usr/local/bin/payments"]
