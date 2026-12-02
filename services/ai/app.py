"""Paper2Lab AI service skeleton (Slice 0). No Groq/model code yet."""

from fastapi import FastAPI


def create_app() -> FastAPI:
    app = FastAPI(title="paper2lab-ai")

    @app.get("/healthz")
    def healthz() -> dict:
        return {"status": "ok"}

    return app


app = create_app()
