import type { AgentTrace } from "../types/sekura";
export function verifiedSubjects(traces: AgentTrace[]) {
  const event = [...traces]
    .sort((a, b) => b.created_at.localeCompare(a.created_at))
    .find((t) => t.tool_name === "count_affected_subjects" && t.output_json);
  try {
    const count = JSON.parse(
      event?.output_json || "{}",
    ).verified_unique_subjects;
    return typeof count === "number" ? count : undefined;
  } catch {
    return undefined;
  }
}
export function redact(text: string) {
  return text
    .replace(/[\w.+-]+@[\w.-]+/g, "[email]")
    .replace(/\b\d{16}\b/g, "[NIK]")
    .replace(/(?:\+?62|0)8[\d -]{7,}/g, "[telepon]");
}

// Free text, destinations, addresses and raw access logs are not part of the UI projection.
const visibleFields = new Set([
  "authorized",
  "verdict",
  "status",
  "requested_rows",
  "permitted_max_rows",
  "is_break_glass",
  "hours_back",
  "window_hours",
  "total_events",
  "failed_logins",
  "foreign_ip_events",
  "risk_level",
  "matched_table",
  "matched_columns",
  "match_percentage",
  "sample_row_count",
  "unique_subject_count",
  "target_table_rows",
  "data_categories",
  "is_specific_data",
  "confidence_level",
  "verified_unique_subjects",
  "estimated_exposed_rows",
  "evidence_count",
  "match_result_count",
  "has_specific_data",
  "uu_pdp_notification_required",
  "deadline_hours",
  "severity_tier",
  "version",
  "recipient_type",
  "content_hash",
  "created_at",
  "checked_at",
  "valid_until",
  "used_at",
]);
export function prettyJson(raw: string) {
  try {
    const data: unknown = JSON.parse(raw);
    if (!data || typeof data !== "object" || Array.isArray(data))
      return "Payload tidak dapat ditampilkan.";
    const output: Record<string, unknown> = {};
    for (const [key, value] of Object.entries(data)) {
      if (!visibleFields.has(key)) {
        output[key] = "[disamarkan]";
      } else if (Array.isArray(value)) {
        output[key] = value.map((x) =>
          typeof x === "string" ? redact(x) : "[disamarkan]",
        );
      } else {
        output[key] =
          typeof value === "string"
            ? redact(value)
            : typeof value === "object"
              ? "[disamarkan]"
              : value;
      }
    }
    return JSON.stringify(output, null, 2);
  } catch {
    return "Payload tidak dapat ditampilkan.";
  }
}
