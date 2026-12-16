// Node 22.18+ supports the project's erasable TypeScript syntax directly.
import test from "node:test";
import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { previewHash } from "../src/lib/draftHash.ts";
import { prettyJson, redact, verifiedSubjects } from "../src/lib/trace.ts";

test("hash pratinjau memakai panjang byte UTF-8 seperti ComputeDraftHash", async () => {
  const canonical = "9:regulator\n4:demo\n5:café\n3:目";
  const expected = createHash("sha256").update(canonical).digest("hex");
  const fields = ["regulator", "demo", "café", "目"];
  assert.equal(await previewHash(fields), expected);
  assert.notEqual(await previewHash([...fields.slice(0, 3), "目\n"]), expected);
});

test("ringkasan memakai hitungan terbaru meskipun urutan langkah agen diulang", () => {
  const result = (s, n) => ({
    tool_name: "count_affected_subjects",
    created_at: "2026-01-01T00:00:0" + s + "Z",
    output_json: JSON.stringify({ verified_unique_subjects: n }),
  });
  assert.equal(verifiedSubjects([result(5, 0), result(2, 8)]), 0);
  assert.equal(verifiedSubjects([]), undefined);
  assert.equal(
    verifiedSubjects([{ ...result(1, 4), output_json: "invalid" }]),
    undefined,
  );
});

test("payload agen menyembunyikan teks bebas dan kontak, serta menolak JSON rusak", () => {
  const payload = prettyJson(
    JSON.stringify({
      body_markdown: "private",
      source_ip: "private",
      unique_ips: ["private"],
      data_categories: ["kontak_email"],
      verified_unique_subjects: 2,
      error: "private",
    }),
  );
  assert.doesNotMatch(payload, /private/);
  assert.equal(JSON.parse(payload).verified_unique_subjects, 2);
  assert.deepEqual(JSON.parse(payload).data_categories, ["kontak_email"]);
  assert.doesNotMatch(prettyJson("private"), /private/);
  assert.equal(
    redact("test@example.invalid 0000000000000000 081234567890"),
    "[email] [NIK] [telepon]",
  );
});
