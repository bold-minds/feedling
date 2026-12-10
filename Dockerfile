# A Go program of the app, built small: Compose builds it with `PROGRAM` set to its folder (compose.yaml).
# One Dockerfile for each program: copy this file beside the program's name for another.
# Base images are pinned by digest; bump one on purpose, never by a floating tag.
FROM golang:1.26-alpine@sha256:7092ef53ed1c692a612acc4547cd4f7779deff8936f5e12bd0da12e61fc06b95 AS build
ARG PROGRAM=./cmd/app
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/program "$PROGRAM"

FROM alpine:3.22@sha256:49340b346798875b5592e5d420241f2f9cfba5f47e62ebb1446a1b34734e898f
RUN adduser -D -u 10001 app && mkdir /data && chown app /data
USER app
COPY --from=build /out/program /program
ENTRYPOINT ["/program"]
