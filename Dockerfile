FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /defanger .

FROM alpine:3.23
COPY --from=builder /defanger /defanger
EXPOSE 8080
ENTRYPOINT ["/defanger"]
