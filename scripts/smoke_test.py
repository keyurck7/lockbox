"""Exercise the actual HTTP API and PostgreSQL. Python standard library only."""
import argparse
import base64
import hashlib
import hmac
import json
import os
import time
import urllib.error
import urllib.request
from pathlib import Path

BASE = os.environ.get("API_URL", "http://localhost:8080")
# Keep the local demo usable without configuration. Environment overrides .env.
def local_secret():
    if "JWT_SECRET" in os.environ:
        return os.environ["JWT_SECRET"]
    env = Path(__file__).resolve().parents[1] / ".env"
    if env.exists():
        for line in env.read_text(encoding="utf-8-sig").splitlines():
            if line.strip().startswith("JWT_SECRET="):
                return line.split("=", 1)[1].strip().strip("\"'")
    return "lockbox-local-demo-only"

SECRET = local_secret()

def token(subject, email, secret=SECRET):
    def b64(data):
        return base64.urlsafe_b64encode(data).decode().rstrip("=")
    header = b64(b'{"alg":"HS256","typ":"JWT"}')
    payload = b64(json.dumps({"sub": subject, "email": email}, separators=(",", ":")).encode())
    body = f"{header}.{payload}"
    signature = b64(hmac.new(secret.encode(), body.encode(), hashlib.sha256).digest())
    return f"{body}.{signature}"

def request(method, path, auth=None, body=None, expected=200):
    headers = {"Content-Type": "application/json"}
    if auth is not None:
        headers["Authorization"] = f"Bearer {auth}"
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(BASE + path, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=10) as response:
            status, raw = response.status, response.read()
    except urllib.error.HTTPError as error:
        status, raw = error.code, error.read()
    if status != expected:
        raise AssertionError(f"{method} {path}: expected {expected}, got {status}: {raw!r}")
    print(f"PASS {method:6} {path:24} {status}")
    return json.loads(raw) if raw else None

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--tokens", action="store_true", help="Print local demo tokens")
    args = parser.parse_args()
    alice, bob = token("user-1", "alice@example.com"), token("user-2", "bob@example.com")
    if args.tokens:
        print(json.dumps({"alice": alice, "bob": bob}))
        return
    request("GET", "/health")
    request("GET", "/notes", expected=401)
    request("GET", "/notes", "garbage", expected=401)
    request("GET", "/notes", token("user-1", "alice@example.com", "wrong-secret"), expected=401)
    request("POST", "/notes", alice, {"title": "  ", "content": ""}, 400)
    request("POST", "/notes", bob, {"title": "Spoof", "content": "", "owner_id": "user-1"}, 400)
    request("GET", "/notes/invalid", alice, expected=400)
    suffix = str(time.time_ns())
    a = b = None
    try:
        a = request("POST", "/notes", alice, {"title": "Alice " + suffix, "content": "Alice private"}, 201)
        b = request("POST", "/notes", bob, {"title": "Bob " + suffix, "content": "Bob private"}, 201)
        ap, bp = f"/notes/{a['id']}", f"/notes/{b['id']}"
        al, bl = request("GET", "/notes", alice), request("GET", "/notes", bob)
        assert a["id"] in {n["id"] for n in al} and b["id"] not in {n["id"] for n in al}
        assert b["id"] in {n["id"] for n in bl} and a["id"] not in {n["id"] for n in bl}
        assert request("GET", ap, alice)["content"] == "Alice private"
        request("GET", ap, bob, expected=404)
        request("GET", bp, alice, expected=404)
        request("PUT", ap, bob, {"title": "Hacked", "content": ""}, 404)
        request("DELETE", ap, bob, expected=404)
        assert request("GET", ap, alice)["content"] == "Alice private"
        changed = request("PUT", ap, alice, {"title": "Alice updated", "content": "New content"})
        assert changed["title"] == "Alice updated" and changed["content"] == "New content"
        request("DELETE", ap, alice, expected=204)
        request("GET", ap, alice, expected=404)
        a = None
        request("DELETE", bp, bob, expected=204)
        b = None
    finally:
        for note, auth in [(a, alice), (b, bob)]:
            if note is not None:
                try:
                    request("DELETE", f"/notes/{note['id']}", auth, expected=204)
                except Exception as error:
                    print("Cleanup:", error)
    print("All API smoke checks passed, including ownership isolation.")

if __name__ == "__main__":
    main()
