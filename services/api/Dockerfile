# syntax=docker/dockerfile:1

FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod ./
# COPY go.sum ./   # TODO: uncomment once dependencies are added
RUN go mod download 2>/dev/null || true
COPY . .
RUN go build -o /out/api ./services/api

FROM alpine:3.20
COPY --from=build /out/api /usr/local/bin/api
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/api"]
