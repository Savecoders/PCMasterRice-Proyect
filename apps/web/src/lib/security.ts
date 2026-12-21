export function loopbackURL(value: string): URL {
  const url = new URL(value);
  if (
    url.protocol !== "http:" ||
    !["127.0.0.1", "localhost", "[::1]"].includes(url.hostname) ||
    url.username ||
    url.password ||
    url.pathname !== "/" ||
    url.search ||
    url.hash
  )
    throw new Error("Invalid local service configuration");
  return url;
}
export function strongSecret(value: string | undefined): string {
  if (
    !value ||
    Buffer.byteLength(value) < 32 ||
    new Set(value).size < 12 ||
    /change.?me|default|example|placeholder|your.?secret/i.test(value)
  )
    throw new Error("Invalid secret configuration");
  return value;
}
