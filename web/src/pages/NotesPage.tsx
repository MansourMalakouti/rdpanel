import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { useTranslation } from "react-i18next";

import { api } from "@/api/client";
import { EmptyState, ErrorState, PageHeader } from "@/components";
import { Input } from "@/components/ui/input";

interface Note {
  audit_id: number;
  device_id: string;
  company: string;
  host: string;
  technician: string;
  result: string;
  body: string;
  ticket: string;
  started_at: string;
}

export function NotesPage() {
  const { t } = useTranslation();
  const [search, setSearch] = useState("");
  const query = useQuery({ queryKey: ["arina-notes"], queryFn: () => api.request<{ data: Note[] }>("/arina/notes") });
  const all = query.data?.data ?? [];
  const q = search.trim().toLowerCase();
  const rows = all.filter((n) => !q || [n.device_id, n.host, n.company, n.technician, n.body, n.ticket].some((v) => v.toLowerCase().includes(q)));

  return (
    <div className="space-y-4">
      <PageHeader title={t("notes.title")} description={t("notes.description")} />
      {query.isError ? (
        <ErrorState error={query.error} onRetry={() => void query.refetch()} />
      ) : query.isPending ? null : all.length === 0 ? (
        <EmptyState title={t("notes.empty")} />
      ) : (
        <>
          <Input className="max-w-xs" value={search} onChange={(e) => setSearch(e.target.value)} placeholder={t("notes.search")} aria-label={t("notes.search")} />
          <div className="overflow-x-auto rounded-lg border">
            <table className="w-full text-sm">
              <thead className="bg-muted/50 text-muted-foreground">
                <tr>
                  {["time", "computer", "company", "technician", "result", "note", "ticket"].map((k) => (
                    <th key={k} className="px-3 py-2 text-start font-medium">
                      {t(`notes.columns.${k}`)}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {rows.map((n) => (
                  <tr key={n.audit_id} className="border-t align-top">
                    <td className="px-3 py-2 whitespace-nowrap">{new Date(n.started_at).toLocaleString()}</td>
                    <td className="px-3 py-2">{n.host || n.device_id}</td>
                    <td className="px-3 py-2">{n.company || "—"}</td>
                    <td className="px-3 py-2">{n.technician}</td>
                    <td className="px-3 py-2 whitespace-nowrap">{t(`notes.results.${n.result}`)}</td>
                    <td className="px-3 py-2 whitespace-pre-wrap" dir="auto">
                      {n.body || "—"}
                    </td>
                    <td className="px-3 py-2">{n.ticket || "—"}</td>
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
