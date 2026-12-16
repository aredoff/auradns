# syntax=docker/dockerfile:1

FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git make

WORKDIR /src
COPY coredns/gomod/go.mod coredns/gomod/go.sum ./
COPY pkg/policy ./pkg/policy
COPY coredns/plugin/auraguard ./coredns/plugin/auraguard

RUN --mount=type=cache,target=/tmp/coredns-src \
    if [ ! -d /tmp/coredns-src/.git ]; then \
      git clone --depth 1 --branch v1.11.3 https://github.com/coredns/coredns /tmp/coredns-src; \
    fi && \
    cp -a /tmp/coredns-src /coredns

WORKDIR /coredns
RUN cp -r /src/coredns/plugin/auraguard ./plugin/auraguard && \
    sed -i '/^cache:/i auraguard:github.com/coredns/coredns/plugin/auraguard' plugin.cfg && \
    go mod edit -replace github.com/auradns/auradns=/src && \
    go mod edit -require github.com/auradns/auradns@v0.0.0

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    GOFLAGS=-buildvcs=false make gen

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    GOFLAGS=-buildvcs=false make

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=builder /coredns/coredns /coredns
COPY coredns/Corefile /Corefile
COPY coredns/common.corefile /common.corefile
COPY coredns/entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh /coredns

ENTRYPOINT ["/entrypoint.sh"]
