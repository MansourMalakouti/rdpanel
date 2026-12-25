import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { useTranslation } from "react-i18next";

import { api } from "@/api/client";
import { ErrorState, RelativeTime } from "@/components";
import { Input } from "@/components/ui/input";

interface Report {
  data: { device_id: string; os: string; updated_at: string; items: { name: string; version: string; publisher: string }[] }[];
}

/** Programs installed on one device (ArinaDesk report). */
export function DeviceSoftware({ rustdeskId }: { rustdeskId: string }) {
  const { t } = useTranslation();
  const [search, setSearch] = useState("");
  const query = useQuery({ queryKey: ["arina-software"], queryFn: () => api.request<Report>("/arina/software") });

  if (query.isError) return <ErrorState error={query.error} onRetry={() => void query.refetch()} />;
  if (query.isPending) return null;
  const report = query.data.data.find((d) => d.device_id === rustdeskId);
  if (!report) return <p className="text-sm text-muted-foreground">{t("software.none")}</p>;
  const q = search.trim().toLowerCase();
  const items = report.items
    .filter((i) => !q || [i.name, i.version, i.publisher].some((v) => v.toLowerCase().includes(q)))
    .sort((a, b) => a.name.localeCompare(b.name));

  return (
    <div className="space-y-3">
      <div className="text-sm text-muted-foreground">
        {report.os} · {items.length} · <RelativeTime iso={report.updated_at} />
      </div>
      <Input value={search} onChange={(e) => setSearch(e.target.value)} placeholder={t("software.search")} aria-label={t("software.search")} />
      <ul className="divide-y rounded-md border text-sm">
        {items.map((i) => (
          <li key={`${i.name}-${i.version}`} className="flex items-start justify-between gap-3 px-3 py-2">
            <div className="min-w-0">
              <div className="font-medium break-words">{i.name}</div>
              <div className="text-xs text-muted-foreground">{i.publisher}</div>
            </div>
            <span dir="ltr" className="shrink-0 text-xs">
              {i.version || "—"}
            </span>
          </li>
        ))}
      </ul>
    </div>
  );
}
