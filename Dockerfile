
FROM golang:1.25.7-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o main_app ./cmd/api/main.go

RUN go build -o migrate_cmd ./cmd/migrate/main.go


FROM alpine:latest

WORKDIR /root/

# Копируем скомпилированные бинарники из первого этапа
COPY --from=builder /app/main_app .
COPY --from=builder /app/migrate_cmd .

COPY --from=builder /app/migration ./migration


EXPOSE 8080

CMD ["./main_app"]