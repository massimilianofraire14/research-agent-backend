FROM golang:1.26.5-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /research-agent-backend .

FROM alpine:3.24

WORKDIR /app

COPY --from=builder /research-agent-backend /usr/local/bin/research-agent-backend

EXPOSE 8787

CMD ["research-agent-backend"]