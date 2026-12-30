import { NextRequest } from "next/server";
async function proxy(r: NextRequest) {
  if (
    r.method !== "GET" &&
    r.headers.get("origin") !== "http://" + r.headers.get("host") &&
    r.headers.get("origin") !== "https://" + r.headers.get("host")
  )
    return new Response(null, { status: 403 });
  const key = r.headers.get("authorization") || "Bearer demo-admin";
  return fetch(
    (process.env.GATEWAY_URL || "http://127.0.0.1:8787") +
      r.nextUrl.pathname +
      r.nextUrl.search,
    {
      method: r.method,
      headers: { Authorization: key, "Content-Type": "application/json" },
      body: r.method === "GET" ? undefined : await r.text(),
      cache: "no-store",
    },
  );
}
export { proxy as GET, proxy as POST, proxy as PUT };
