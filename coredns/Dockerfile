FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git make gcc musl-dev

WORKDIR /src
COPY coredns/gomod/go.mod coredns/gomod/go.sum ./
COPY pkg/policy ./pkg/policy
COPY coredns/plugin/auraguard ./coredns/plugin/auraguard

RUN git clone --depth 1 --branch v1.11.3 https://github.com/coredns/coredns /coredns

WORKDIR /coredns
RUN cp -r /src/coredns/plugin/auraguard ./plugin/auraguard
RUN sed -i '/^forward:/i auraguard:github.com/coredns/coredns/plugin/auraguard' plugin.cfg
RUN go mod edit -replace github.com/auradns/auradns=/src
RUN go mod edit -require github.com/auradns/auradns@v0.0.0
RUN GOFLAGS=-buildvcs=false make gen
RUN GOFLAGS=-buildvcs=false make

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=builder /coredns/coredns /coredns
COPY coredns/Corefile /Corefile
COPY coredns/common.corefile /common.corefile
COPY coredns/entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh /coredns

ENTRYPOINT ["/entrypoint.sh"]
