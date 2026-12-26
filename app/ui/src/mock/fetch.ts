import { fixtures } from "./handlers";

// A fetch that answers Connect JSON calls from the in-memory fixtures, so a staging build can run
// with no API behind it. Data lives per page load. Built only when VITE_MOCK_API=true (see connect.ts).
// shortcut: the fixtures are the e2e ones (one admin, one campaign); extend them as screens need it.
export function mockFetch(seen: string): typeof fetch {
  const handlers = fixtures(seen);
  return async (input, init) => {
    const url = typeof input === "string" ? input : input instanceof URL ? input.href : input.url;
    const method = url.split("/fitter.v1.")[1];
    const json = (status: number, body: unknown) =>
      new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });
    const handler = handlers[method];
    if (!handler) return json(501, { code: "unimplemented", message: `no mock for ${method}` });
    try {
      return json(200, handler(JSON.parse(String(init?.body || "{}"))));
    } catch (err) {
      return json(400, err);
    }
  };
}
