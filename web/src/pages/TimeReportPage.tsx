import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { useTranslation } from "react-i18next";

import { api } from "@/api/client";
import { EmptyState, ErrorState, PageHeader } from "@/components";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

interface Row {
  company: string;
  technician: string;
  sessions: number;
  seconds: number;
}

const day = (d: Date) => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
const hours = (s: number) => `${Math.floor(s / 3600)}:${String(Math.round(s / 60) % 60).padStart(2, "0")}`;
// quoted, and formula characters defused for spreadsheets
const cell = (v: string | number) => `"${String(v).replace(/^[=+\-@]/, "'$&").replace(/"/g, '""')}"`;

function total(rows: Row[], key: "company" | "technician") {
  const out = new Map<string, { sessions: number; seconds: number }>();
  for (const r of rows) {
    const g = out.get(r[key]) ?? { sessions: 0, seconds: 0 };
    out.set(r[key], { sessions: g.sessions + r.sessions, seconds: g.seconds + r.seconds });
  }
  return [...out].sort((a, b) => b[1].seconds - a[1].seconds);
}

export function TimeReportPage() {
  const { t } = useTranslation();
  const [from, setFrom] = useState(() => day(new Date(new Date().getFullYear(), new Date().getMonth(), 1)));
  const [to, setTo] = useState(() => day(new Date()));
  const valid = !!from && !!to && from <= to;
  const query = useQuery({
    queryKey: ["arina-report", from, to],
    enabled: valid,
    queryFn: () => {
      const end = new Date(`${to}T00:00:00`);
      end.setDate(end.getDate() + 1); // "to" is inclusive
      const params = new URLSearchParams({ from: new Date(`${from}T00:00:00`).toISOString(), to: end.toISOString() });
      return api.request<{ data: Row[] }>(`/arina/report?${params.toString()}`);
    },
  });
  const rows = query.data?.data ?? [];

  const download = () => {
    const lines = [["company", "technician", "sessions", "hours"], ...rows.map((r) => [r.company, r.technician, r.sessions, (r.seconds / 3600).toFixed(2)])];
    const url = URL.createObjectURL(new Blob(["\ufeff" + lines.map((l) => l.map(cell).join(",")).join("\n")], { type: "text/csv" }));
    const a = document.createElement("a");
    a.href = url;
    a.download = `time-report-${from}-${to}.csv`;
    a.click();
    URL.revokeObjectURL(url);
  };

  return (
    <div className="space-y-4">
      <PageHeader title={t("timeReport.title")} description={t("timeReport.description")} />
      <div className="flex flex-wrap items-end gap-3">
        <label className="space-y-1 text-sm">
          <span>{t("timeReport.from")}</span>
          <Input type="date" value={from} onChange={(e) => setFrom(e.target.value)} />
        </label>
        <label className="space-y-1 text-sm">
          <span>{t("timeReport.to")}</span>
          <Input type="date" value={to} onChange={(e) => setTo(e.target.value)} />
        </label>
        <Button variant="outline" disabled={!rows.length} onClick={download}>
          {t("timeReport.csv")}
        </Button>
      </div>
      {query.isError ? (
        <ErrorState error={query.error} onRetry={() => void query.refetch()} />
      ) : !valid || query.isPending ? null : rows.length === 0 ? (
        <EmptyState title={t("timeReport.empty")} />
      ) : (
        <div className="grid gap-4 lg:grid-cols-2">
          {(["company", "technician"] as const).map((key) => (
            <div key={key} className="overflow-x-auto rounded-lg border">
              <table className="w-full text-sm">
                <thead className="bg-muted/50 text-muted-foreground">
                  <tr>
                    {[key, "sessions", "hours"].map((k) => (
                      <th key={k} className="px-3 py-2 text-start font-medium">
                        {t(`timeReport.${k}`)}
                      </th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {total(rows, key).map(([name, v]) => (
                    <tr key={name} className="border-t">
                      <td className="px-3 py-2">{name || t("timeReport.none")}</td>
                      <td className="px-3 py-2">{v.sessions}</td>
                      <td className="px-3 py-2">{hours(v.seconds)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
