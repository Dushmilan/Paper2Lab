from fastapi.testclient import TestClient

from app import create_app


def client():
    return TestClient(create_app())


def test_healthz():
    assert client().get("/healthz").json() == {"status": "ok"}
