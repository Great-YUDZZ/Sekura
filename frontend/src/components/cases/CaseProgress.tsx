import { Check } from "lucide-react";
import type { CaseState } from "../../types/sekura";
const positions: Record<CaseState, number> = {
  dugaan: 0,
  investigasi: 1,
  menunggu_keputusan: 2,
  nyaris_bocor: 3,
  sah: 3,
  insiden: 3,
  draf_disusun: 4,
  menunggu_approval: 4,
  disetujui: 5,
  terkirim: 6,
  gagal_kirim: 6,
};
export function CaseProgress({ state }: { state: CaseState }) {
  const steps = [
    "Dugaan",
    "Investigasi",
    "Menunggu Keputusan",
    ...(state === "sah" || state === "nyaris_bocor"
      ? [state === "sah" ? "Sah" : "Nyaris Bocor"]
      : [
          "Insiden",
          "Draf",
          "Disetujui",
          state === "gagal_kirim" ? "Gagal Kirim" : "Terkirim",
        ]),
  ];
  const current = positions[state];
  return (
    <ol className="steps" aria-label="Tahapan kasus">
      {steps.map((s, i) => (
        <li
          key={i}
          aria-current={i === current ? "step" : undefined}
          className={i < current ? "done" : ""}
        >
          <span>{i < current ? <Check size={14} /> : i + 1}</span>
          {s}
        </li>
      ))}
    </ol>
  );
}
