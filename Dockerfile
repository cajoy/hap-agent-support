FROM golang:1.24-alpine AS builder
WORKDIR /build
COPY go.mod go.sum ./
COPY vendor/ ./vendor/
COPY . .
RUN CGO_ENABLED=0 go build -mod=vendor -o /agent ./main.go

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
WORKDIR /agent
COPY --from=builder /agent /agent/agent
COPY hap.yaml agent.config.yaml ./
COPY knowledge/ ./knowledge/
COPY prompts/ ./prompts/
COPY schemas/ ./schemas/
EXPOSE 8080
ENTRYPOINT ["/agent/agent"]
