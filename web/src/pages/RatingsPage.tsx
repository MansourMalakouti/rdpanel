import { useQuery } from "@tanstack/react-query";
import { useMemo, useState } from "react";
import { useTranslation } from "react-i18next";

import { api } from "@/api/client";
import { EmptyState, ErrorState, PageHeader, RelativeTime } from "@/components";
import { Input } from "@/components/ui/input";
import { cn } from "@/lib/utils";

interface Rating {
  device_id: string;
  technician_id: string;
  technician_name: string;
  stars: number;
  reasons: string;
  comment: string;
  created_at: string;
}

const technician = (r: Rating) => r.technician_name || r.technician_id || "—";
const average = (rows: Rating[]) => (rows.length ? (rows.reduce((s, r) => s + r.stars, 0) / rows.length).toFixed(1) : "—");

function Stars({ value }: { value: number }) {
  return (
    <span dir="ltr" className={cn("whitespace-nowrap", value <= 2 ? "text-destructive" : "text-amber-500")} aria-label={`${value}/5`}>
      {"★".repeat(value)}
      <span className="text-muted-foreground">{"★".repeat(5 - value)}</span>
    </span>
  );
}

export function RatingsPage() {
  const { t } = useTranslation();
  const [search, setSearch] = useState("");
  const [lowOnly, setLowOnly] = useState(false);
  const query = useQuery({
    queryKey: ["arina-ratings"],
    queryFn: () => api.request<{ data: Rating[] }>("/arina/ratings"),
    refetchInterval: 60_000,
  });
  const all = useMemo(() => query.data?.data ?? [], [query.data]);
  const rows = useMemo(() => {
    const q = search.trim().toLowerCase();
    return all.filter(
      (r) =>
        (!lowOnly || r.stars <= 2) &&
        (!q || [r.device_id, technician(r), r.comment, r.reasons].some((v) => v.toLowerCase().includes(q))),
    );
  }, [all, search, lowOnly]);
  const byTechnician = useMemo(() => {
    const groups = new Map<string, Rating[]>();
    for (const r of all) groups.set(technician(r), [...(groups.get(technician(r)) ?? []), r]);
    return [...groups].sort((a, b) => b[1].length - a[1].length);
  }, [all]);

  const cards = [
    [t("ratings.average"), average(all)],
    [t("ratings.total"), all.length],
    [t("ratings.low"), all.filter((r) => r.stars <= 2).length],
  ] as const;

  return (
    <div className="space-y-4">
      <PageHeader title={t("ratings.title")} description={t("ratings.description")} />
      {query.isError ? (
        <ErrorState error={query.error} onRetry={() => void query.refetch()} />
      ) : query.isPending ? null : all.length === 0 ? (
        <EmptyState title={t("ratings.empty")} />
      ) : (
        <>
          <div className="grid gap-3 sm:grid-cols-3">
            {cards.map(([label, value]) => (
              <div key={label} className="rounded-lg border bg-card p-4">
                <div className="text-sm text-muted-foreground">{label}</div>
                <div className="text-2xl font-semibold">{value}</div>
              </div>
            ))}
          </div>
          <div className="flex flex-wrap gap-2">
            {byTechnician.map(([name, list]) => (
              <button key={name} type="button" className="rounded-full border px-3 py-1 text-sm hover:bg-muted" onClick={() => setSearch(name === "—" ? "" : name)}>
                {name} · {average(list)} ({list.length})
              </button>
            ))}
          </div>
          <div className="flex flex-wrap items-center gap-3">
            <Input className="max-w-xs" value={search} onChange={(e) => setSearch(e.target.value)} placeholder={t("ratings.search")} aria-label={t("ratings.search")} />
            <label className="flex items-center gap-2 text-sm">
              <input type="checkbox" checked={lowOnly} onChange={(e) => setLowOnly(e.target.checked)} />
              {t("ratings.lowOnly")}
            </label>
          </div>
          <div className="overflow-x-auto rounded-lg border">
            <table className="w-full text-sm">
              <thead className="bg-muted/50 text-muted-foreground">
                <tr>
                  {["time", "device", "technician", "stars", "comment"].map((k) => (
                    <th key={k} className="px-3 py-2 text-start font-medium">
                      {t(`ratings.columns.${k}`)}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {rows.map((r, i) => (
                  <tr key={`${r.created_at}-${r.device_id}-${i}`} className="border-t align-top">
                    <td className="px-3 py-2 whitespace-nowrap">
                      <RelativeTime iso={r.created_at} />
                    </td>
                    <td className="px-3 py-2 font-mono">{r.device_id}</td>
                    <td className="px-3 py-2">{technician(r)}</td>
                    <td className="px-3 py-2">
                      <Stars value={r.stars} />
                    </td>
                    <td className="px-3 py-2" dir="auto">
                      {[r.reasons, r.comment].filter(Boolean).join(" — ") || "—"}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </>
      )}
    </div>
  );
}
