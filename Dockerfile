# syntax=docker/dockerfile:1.7

FROM golang:1.26-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags='-s -w' -o /out/server ./cmd/server

FROM alpine:3

WORKDIR /app

COPY --from=build /out/server /app/server

EXPOSE 3000

ENV PORT=3000

ENTRYPOINT ["/app/server"]
