import { useQuery } from "@tanstack/react-query";
import { Fragment, useState } from "react";
import { useTranslation } from "react-i18next";

import { api } from "@/api/client";
import { EmptyState, ErrorState, PageHeader, RelativeTime } from "@/components";
import { Input } from "@/components/ui/input";

interface Device {
  device_id: string;
  company: string;
  host: string;
  warnings: number;
  problems: number;
  checks: string;
  updated_at: string;
}

interface Check {
  title: string;
  value: string;
  level: string;
}

const MARK: Record<string, string> = { ok: "✅", info: "ℹ️", warn: "⚠️", bad: "❌" };

function parse(raw: string): Check[] {
  try {
    const v: unknown = JSON.parse(raw);
    return Array.isArray(v) ? (v as Check[]) : [];
  } catch {
    return [];
  }
}

export function InventoryPage() {
  const { t } = useTranslation();
  const [search, setSearch] = useState("");
  const [attention, setAttention] = useState(false);
  const [open, setOpen] = useState("");
  const query = useQuery({
    queryKey: ["arina-inventory"],
    queryFn: () => api.request<{ data: Device[] }>("/arina/inventory"),
    refetchInterval: 60_000,
  });
  const all = query.data?.data ?? [];
  const q = search.trim().toLowerCase();
  const rows = all.filter(
    (d) => (!attention || d.problems + d.warnings > 0) && (!q || [d.device_id, d.host, d.company, d.checks].some((v) => v.toLowerCase().includes(q))),
  );

  return (
    <div className="space-y-4">
      <PageHeader title={t("inventory.title")} description={t("inventory.description")} />
      {query.isError ? (
        <ErrorState error={query.error} onRetry={() => void query.refetch()} />
      ) : query.isPending ? null : all.length === 0 ? (
        <EmptyState title={t("inventory.empty")} />
      ) : (
        <>
          <div className="flex flex-wrap items-center gap-3">
            <Input className="max-w-xs" value={search} onChange={(e) => setSearch(e.target.value)} placeholder={t("inventory.search")} aria-label={t("inventory.search")} />
            <label className="flex items-center gap-2 text-sm">
              <input type="checkbox" checked={attention} onChange={(e) => setAttention(e.target.checked)} />
              {t("inventory.attention")}
            </label>
          </div>
          <div className="overflow-x-auto rounded-lg border">
            <table className="w-full text-sm">
              <thead className="bg-muted/50 text-muted-foreground">
                <tr>
                  {["host", "device", "company", "status", "updated"].map((k) => (
                    <th key={k} className="px-3 py-2 text-start font-medium">
                      {t(`inventory.columns.${k}`)}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {rows.map((d) => (
                  <Fragment key={d.device_id}>
                    <tr className="border-t">
                      <td className="px-3 py-2">
                        <button type="button" className="font-medium underline-offset-2 hover:underline" aria-expanded={open === d.device_id} onClick={() => setOpen(open === d.device_id ? "" : d.device_id)}>
                          {d.host || d.device_id}
                        </button>
                      </td>
                      <td className="px-3 py-2 font-mono">{d.device_id}</td>
                      <td className="px-3 py-2">{d.company || "—"}</td>
                      <td className="px-3 py-2 whitespace-nowrap">
                        {d.problems + d.warnings === 0 ? "✅" : `❌ ${d.problems} · ⚠️ ${d.warnings}`}
                      </td>
                      <td className="px-3 py-2 whitespace-nowrap">
                        <RelativeTime iso={d.updated_at} />
                      </td>
                    </tr>
                    {open === d.device_id && (
                      <tr className="border-t bg-muted/30">
                        <td colSpan={5} className="px-3 py-2">
                          <ul className="space-y-1" dir="rtl">
                            {parse(d.checks).map((c, i) => (
                              <li key={i} className="whitespace-pre-line">
                                {MARK[c.level] ?? ""} <strong>{c.title}:</strong> <bdi>{c.value}</bdi>
                              </li>
                            ))}
                          </ul>
                        </td>
                      </tr>
                    )}
                  </Fragment>
                ))}
              </tbody>
            </table>
          </div>
        </>
      )}
    </div>
  );
}
