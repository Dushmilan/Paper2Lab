async function check(url: string): Promise<{ url: string; ok: boolean; detail: string }> {
  try {
    const res = await fetch(url, { cache: "no-store" });
    const body = await res.text();
    const ok = res.ok && body.includes('"status":"ok"');
    return { url, ok, detail: ok ? "ok" : `HTTP ${res.status}: ${body.slice(0, 120)}` };
  } catch (err) {
    return { url, ok: false, detail: `unreachable: ${err instanceof Error ? err.message : String(err)}` };
  }
}

export default async function Home() {
  const apiBase = process.env.API_INTERNAL_URL ?? "http://localhost:8080";
  const aiBase = process.env.AI_INTERNAL_URL ?? "http://localhost:8000";
  const [api, ai] = await Promise.all([check(`${apiBase}/healthz`), check(`${aiBase}/healthz`)]);

  return (
    <main>
      <h1>Paper2Lab</h1>
      <p>Slice 0 skeleton — service status:</p>
      <ul>
        <li>
          api: {api.ok ? "ok" : `DOWN — ${api.url} — ${api.detail}`}
        </li>
        <li>
          ai: {ai.ok ? "ok" : `DOWN — ${ai.url} — ${ai.detail}`}
        </li>
      </ul>
    </main>
  );
}
