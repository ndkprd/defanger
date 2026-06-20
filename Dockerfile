FROM docker.io/library/golang:1.26.4-alpine3.24 AS builder
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /defanger .

FROM docker.io/library/alpine:3.24.1
COPY --from=builder /defanger /defanger
EXPOSE 8080
ENTRYPOINT ["/defanger"]
