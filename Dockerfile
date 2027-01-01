FROM golang:alpine AS builder
RUN apk add --no-cache git nodejs npm
WORKDIR /app
COPY . .
RUN cd cmd/telesrv-admin/web && npm ci && npm run build
RUN CGO_ENABLED=0 go build -trimpath -o /app/bin/owpengram-server ./cmd/telesrv
RUN CGO_ENABLED=0 go build -trimpath -o /app/bin/owpengram-admin-panel ./cmd/telesrv-admin
RUN CGO_ENABLED=0 go build -trimpath -o /app/owpengram-ctl ./cmd/owpengram-ctl

FROM alpine:latest
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /app/bin/ ./bin/
COPY --from=builder /app/owpengram-ctl ./
COPY --from=builder /app/.env.example ./.env.example
COPY --from=builder /app/data/ ./data/

EXPOSE 2398 2600 8080
CMD ["./owpengram-ctl"]
