FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod ./

COPY . .
RUN rm -f go.sum && go mod tidy

RUN CGO_ENABLED=0 GOOS=linux go build -o /tripgenie-api ./cmd/api

FROM alpine:3.20

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /tripgenie-api .
COPY --from=builder /app/migrations ./migrations

EXPOSE 8080

CMD ["./tripgenie-api"]
