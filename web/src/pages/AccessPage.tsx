import { useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";

import { api } from "@/api/client";
import { EmptyState, ErrorState, PageHeader } from "@/components";
import { Button } from "@/components/ui/button";

interface Grant {
  device_id: string;
  host: string;
  password: string;
  granted_at: string;
  until: string;
  revoked_at: string | null;
}

const date = (v: string) => new Date(v).toLocaleString();

export function AccessPage() {
  const { t } = useTranslation();
  const query = useQuery({ queryKey: ["arina-access"], queryFn: () => api.request<{ data: Grant[] }>("/arina/access"), refetchInterval: 20_000 });
  const rows = query.data?.data ?? [];

  return (
    <div className="space-y-4">
      <PageHeader title={t("access.title")} description={t("access.description")} />
      {query.isError ? (
        <ErrorState error={query.error} onRetry={() => void query.refetch()} />
      ) : query.isPending ? null : rows.length === 0 ? (
        <EmptyState title={t("access.empty")} />
      ) : (
        <div className="overflow-x-auto rounded-lg border">
          <table className="w-full text-sm">
            <thead className="bg-muted/50 text-muted-foreground">
              <tr>
                {["computer", "device", "granted", "until", "password"].map((k) => (
                  <th key={k} className="px-3 py-2 text-start font-medium">
                    {t(`access.columns.${k}`)}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {rows.map((g, i) => (
                <tr key={`${g.device_id}-${g.granted_at}-${i}`} className="border-t">
                  <td className="px-3 py-2">{g.host || "—"}</td>
                  <td className="px-3 py-2 font-mono">{g.device_id}</td>
                  <td className="px-3 py-2 whitespace-nowrap">{date(g.granted_at)}</td>
                  <td className="px-3 py-2 whitespace-nowrap">{date(g.until)}</td>
                  <td className="px-3 py-2">
                    {g.password ? (
                      <Button size="sm" variant="outline" onClick={() => void navigator.clipboard.writeText(g.password)}>
                        {t("access.copy")}
                      </Button>
                    ) : (
                      <span className="text-muted-foreground">{t(g.revoked_at ? "access.revoked" : "access.expired")}</span>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
