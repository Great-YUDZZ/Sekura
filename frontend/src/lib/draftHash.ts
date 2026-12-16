// Go ComputeDraftHash uses UTF-8 byte lengths, including for non-ASCII text.
export async function previewHash(fields: string[]) {
  const encoder = new TextEncoder();
  const canonical = fields
    .map((value) => encoder.encode(value).length + ":" + value)
    .join("\n");
  const digest = await crypto.subtle.digest(
    "SHA-256",
    encoder.encode(canonical),
  );
  return Array.from(new Uint8Array(digest), (byte) =>
    byte.toString(16).padStart(2, "0"),
  ).join("");
}
