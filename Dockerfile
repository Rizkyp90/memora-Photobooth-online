# syntax=docker/dockerfile:1
FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
# go.sum is generated on first build. Commit it afterwards for reproducible builds.
RUN go mod tidy && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/memora ./cmd/server

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata wget \
 && adduser -D -u 10001 memora \
 && mkdir -p /data/photos /data/assets \
 && chown -R memora:memora /data
USER memora
COPY --from=build /out/memora /usr/local/bin/memora
EXPOSE 8080
ENTRYPOINT ["memora"]
