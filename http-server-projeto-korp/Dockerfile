# Build
FROM golang:1.26 AS builder

WORKDIR /src

COPY go.mod ./
RUN go mod download

COPY main.go ./

RUN CGO_ENABLED=0 GOOS=linux go build -o /http-server-projeto-korp main.go

# Execução
FROM gcr.io/distroless/static-debian12

COPY --from=builder /http-server-projeto-korp /http-server-projeto-korp

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["/http-server-projeto-korp"]