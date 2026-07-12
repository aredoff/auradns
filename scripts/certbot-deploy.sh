#!/bin/sh
set -e
python3 - <<'PY'
import socket

def docker_request(method, path):
    sock = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
    sock.connect("/var/run/docker.sock")
    request = (
        f"{method} {path} HTTP/1.1\r\n"
        "Host: localhost\r\n"
        "Connection: close\r\n"
        "\r\n"
    )
    sock.sendall(request.encode())
    sock.recv(4096)
    sock.close()

docker_request("POST", "/containers/auradns-coredns/restart")
docker_request("POST", "/containers/auradns-nginx/restart")
PY
