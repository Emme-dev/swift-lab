export function healthResponse(path: string, natsConnected: boolean): Response {
  if (path === "/healthz") {
    return Response.json({ status: "ok" });
  }
  if (path === "/readyz") {
    return Response.json(
      { status: natsConnected ? "ready" : "not_ready" },
      { status: natsConnected ? 200 : 503 },
    );
  }
  return Response.json({ error: "not_found" }, { status: 404 });
}
