# Build
FROM golang:1.26 AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY main.go ./

RUN CGO_ENABLED=0 GOOS=linux go build -o /http-server-projeto-korp main.go

# Execução
FROM alpine:3.24

RUN apk add --no-cache curl

COPY --from=builder /http-server-projeto-korp /http-server-projeto-korp

EXPOSE 8080

RUN adduser -D -H nonroot
USER nonroot:nonroot

ENTRYPOINT ["/http-server-projeto-korp"]