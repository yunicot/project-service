ARG GO_VERSION=1.25.7

FROM golang:${GO_VERSION}-alpine AS builder

ENV CGO_ENABLED=0
ARG SOURCE_CODE="/cmd"

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o /app /src/${SOURCE_CODE}

FROM alpine:latest

WORKDIR /app
COPY --from=builder /app .
EXPOSE 8080

ENTRYPOINT ["./app"]