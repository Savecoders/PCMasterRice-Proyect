import "server-only";
import { request as requestSocket } from "node:http";

// The launcher owns auth storage. Next talks to it over a per-launch socket
// inside a private directory, never through a database connection.
export async function sendCustomerAuth(
  input: Request,
  origin: string,
  body?: string,
): Promise<Response> {
  const socketPath = process.env.STOREFRONT_AUTH_SOCKET;
  if (!socketPath) throw new Error("Customer authentication is not running");
  const url = new URL(input.url);
  const headers: Record<string, string> = {
    host: new URL(origin).host,
    "x-forwarded-for": "127.0.0.1",
  };
  for (const key of ["origin", "cookie", "sec-fetch-site", "content-type", "user-agent"]) {
    const value = input.headers.get(key);
    if (value !== null) headers[key] = value;
  }
  if (body !== undefined) headers["content-length"] = String(Buffer.byteLength(body));
  return new Promise((resolve, reject) => {
    const outbound = requestSocket(
      {
        socketPath,
        path: url.pathname + url.search,
        method: input.method,
        headers,
        signal: AbortSignal.timeout(8000),
        agent: false,
      },
      (incoming) => {
        const chunks: Buffer[] = [];
        incoming.on("data", (chunk: Buffer) => {
          chunks.push(chunk);
        });
        incoming.on("error", reject);
        incoming.on("end", () => {
          const forwarded = new Headers();
          for (const [key, value] of Object.entries(incoming.headers)) {
            if (
              value === undefined ||
              ["connection", "transfer-encoding", "content-length", "keep-alive"].includes(key)
            )
              continue;
            for (const item of Array.isArray(value) ? value : [value]) forwarded.append(key, item);
          }
          forwarded.set("Cache-Control", "no-store");
          resolve(
            new Response(chunks.length ? new Uint8Array(Buffer.concat(chunks)) : null, {
              status: incoming.statusCode ?? 502,
              headers: forwarded,
            }),
          );
        });
      },
    );
    outbound.on("error", reject);
    outbound.end(body);
  });
}
