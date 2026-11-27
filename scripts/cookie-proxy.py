#!/usr/bin/env python3
"""A loopback HTTP proxy that adds a task-ui session cookie to every request.

    cookie-proxy.py <upstream-base> <name=value>

Prints the port it listens on, then serves until it is killed. Chromium's
screenshot flag has no way to sign in, so a shot of a signed in page goes
through this: the browser talks plain HTTP to the proxy, and the proxy adds
the Cookie header the sign in wrote.

Each request takes a fresh upstream connection, forced closed after the
answer, so the header is on every one. An upgrade passes through untouched,
which is what the run window's websocket needs.
"""
import socket
import ssl
import sys
import threading
from urllib.parse import urlsplit

base = sys.argv[1].rstrip("/")
cookie = sys.argv[2]
target = urlsplit(base)
host = target.hostname
port = target.port or (443 if target.scheme == "https" else 80)
tls = target.scheme == "https"


def upstream():
    sock = socket.create_connection((host, port), timeout=60)
    if tls:
        sock = ssl._create_unverified_context().wrap_socket(sock, server_hostname=host)
    return sock


def read_head(sock):
    data = b""
    while b"\r\n\r\n" not in data:
        chunk = sock.recv(65536)
        if not chunk:
            return data
        data += chunk
    return data


def pump(src, dst):
    try:
        while True:
            data = src.recv(65536)
            if not data:
                break
            dst.sendall(data)
    except OSError:
        pass
    finally:
        try:
            dst.shutdown(socket.SHUT_WR)
        except OSError:
            pass


def handle(conn):
    try:
        head = read_head(conn)
        if not head:
            return
        header, _, rest = head.partition(b"\r\n\r\n")
        lines = header.split(b"\r\n")
        out = [lines[0]]
        for line in lines[1:]:
            name = line.split(b":", 1)[0].strip().lower()
            if name in (b"cookie", b"connection", b"proxy-connection"):
                continue
            out.append(line)
        # A host the upstream can route: caddy picks the site by it.
        if tls:
            out = [line for line in out if not line.lower().startswith(b"host:")]
            out.append(b"Host: " + target.netloc.encode())
        out.append(b"Cookie: " + cookie.encode())
        out.append(b"Connection: close")
        up = upstream()
        up.sendall(b"\r\n".join(out) + b"\r\n\r\n" + rest)
        threading.Thread(target=pump, args=(conn, up), daemon=True).start()
        pump(up, conn)
        up.close()
    except OSError:
        pass
    finally:
        try:
            conn.close()
        except OSError:
            pass


server = socket.create_server(("127.0.0.1", 0))
print(server.getsockname()[1], flush=True)
while True:
    conn, _ = server.accept()
    threading.Thread(target=handle, args=(conn,), daemon=True).start()
