"""Account session smoke tests against the live local API; no external packages."""
import http.cookiejar
import json
import urllib.error
import urllib.request
import uuid

from smoke_test import BASE, token

def client():
    jar = http.cookiejar.CookieJar()
    return urllib.request.build_opener(urllib.request.HTTPCookieProcessor(jar)), jar

def request(opener, method, path, expected, body=None, browser=True, extra=None):
    headers = {"Content-Type": "application/json"}
    if browser:
        headers["X-Lockbox-Request"] = "1"
    if extra:
        headers.update(extra)
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(BASE + path, data=data, method=method, headers=headers)
    try:
        with opener.open(req, timeout=15) as response:
            status, raw = response.status, response.read()
    except urllib.error.HTTPError as error:
        status, raw = error.code, error.read()
    assert status == expected, f"{method} {path}: expected {expected}, got {status}: {raw!r}"
    print(f"PASS {method:6} {path:24} {status}")
    return json.loads(raw) if raw else None

def main():
    alice, jar = client()
    bob, _ = client()
    anonymous, _ = client()
    suffix = uuid.uuid4().hex
    a = {"email": f"test-a-{suffix}@example.com", "password": "demo-test-password-a"}
    b = {"email": f"test-b-{suffix}@example.com", "password": "demo-test-password-b"}
    request(anonymous, "GET", "/auth/me", 401)
    request(anonymous, "POST", "/auth/signup", 403, a, browser=False)
    assert request(alice, "POST", "/auth/signup", 201, a)["email"] == a["email"]
    assert request(alice, "GET", "/auth/me", 200)["email"] == a["email"]
    assert any(c.name == "lockbox_session" and c.has_nonstandard_attr("HttpOnly") for c in jar)
    request(bob, "POST", "/auth/signup", 409, a)
    request(bob, "POST", "/auth/signup", 201, b)
    request(alice, "POST", "/notes", 403, {"title": "Blocked"}, browser=False)
    note = request(alice, "POST", "/notes", 201, {"title": "Session test", "content": "Private"})
    path = "/notes/" + str(note["id"])
    try:
        assert request(alice, "GET", path, 200)["content"] == "Private"
        assert request(bob, "GET", "/notes", 200) == []
        request(bob, "GET", path, 404)
        request(bob, "PUT", path, 404, {"title": "Blocked", "content": ""})
        request(bob, "DELETE", path, 404)
        # An invalid bearer must not fall back to Alice's valid session.
        request(alice, "GET", "/notes", 401, extra={"Authorization": "Bearer invalid"})
        request(anonymous, "GET", "/notes", 401, extra={"Authorization": "Bearer "+token("account:1", "test@example.com")})
        saved_cookie = next(c.value for c in jar if c.name == "lockbox_session")
        request(alice, "POST", "/auth/logout", 204)
        request(anonymous, "GET", "/auth/me", 401, extra={"Cookie": "lockbox_session="+saved_cookie})
        request(alice, "GET", "/notes", 401)
        request(alice, "POST", "/auth/login", 401, {**a, "password": "incorrect-password"})
        request(alice, "POST", "/auth/login", 200, a)
        assert request(alice, "GET", path, 200)["content"] == "Private"
    finally:
        # Keep test accounts for inspection but remove the test note when possible.
        request(alice, "POST", "/auth/login", 200, a)
        request(alice, "DELETE", path, 204)
        request(alice, "POST", "/auth/logout", 204)
        request(bob, "POST", "/auth/logout", 204)
    print("Account checks passed. Two randomly named test accounts remain in the local database.")

if __name__ == "__main__":
    main()
