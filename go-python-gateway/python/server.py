"""Internal scoring HTTP service. Intended for local or private networks."""
import json
import os
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

from scorer import score

MAX_BODY = 16 * 1024


class Handler(BaseHTTPRequestHandler):
    def setup(self):
        super().setup()
        self.connection.settimeout(5)

    def respond(self, status, payload):
        body = json.dumps(payload).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self):
        if self.path == "/healthz":
            self.respond(200, {"status": "ok"})
        else:
            self.respond(404, {"error": "not found"})

    def do_POST(self):
        if self.path != "/score":
            self.respond(404, {"error": "not found"})
            return
        try:
            length = int(self.headers.get("Content-Length", "0"))
            if not 0 < length <= MAX_BODY:
                raise ValueError("invalid body length")
            body = self.rfile.read(length)
            if len(body) != length:
                raise ValueError("incomplete body")
            result = score(json.loads(body))
        except (ValueError, RecursionError) as exc:
            self.respond(400, {"error": str(exc) if type(exc) is ValueError else "invalid JSON"})
            return
        except TimeoutError:
            self.respond(408, {"error": "request timed out"})
            return
        self.respond(200, result)


if __name__ == "__main__":
    host = os.environ.get("SCORER_HOST", "127.0.0.1")
    port = int(os.environ.get("SCORER_PORT", "8000"))
    with ThreadingHTTPServer((host, port), Handler) as server:
        server.serve_forever()
