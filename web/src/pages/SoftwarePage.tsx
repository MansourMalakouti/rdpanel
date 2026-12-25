import { useQuery } from "@tanstack/react-query";
import { Fragment, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";

import { api } from "@/api/client";
import { EmptyState, ErrorState, PageHeader, RelativeTime } from "@/components";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

interface Device {
  device_id: string;
  company: string;
  host: string;
  os: string;
  items: { name: string; version: string; publisher: string }[];
}
interface Change {
  device_id: string;
  host: string;
  name: string;
  old_version: string | null;
  new_version: string | null;
  at: string;
}

const REMOTE_TOOLS = /anydesk|teamviewer|ultraviewer|ultravnc|tightvnc|realvnc|ammyy|supremo|splashtop|screenconnect|rustdesk|logmein/i;
// quoted, and formula characters defused for spreadsheets
const cell = (v: string) => `"${v.replace(/^[=+\-@]/, "'$&").replace(/"/g, '""')}"`;

export function SoftwarePage() {
  const { t } = useTranslation();
  const [search, setSearch] = useState("");
  const [company, setCompany] = useState("");
  const [device, setDevice] = useState("");
  const [remote, setRemote] = useState(false);
  const [changesView, setChangesView] = useState(false);
  const [open, setOpen] = useState("");
  const query = useQuery({ queryKey: ["arina-software"], queryFn: () => api.request<{ data: Device[]; changes: Change[] }>("/arina/software") });

  const inCompany = useMemo(() => (query.data?.data ?? []).filter((d) => !company || d.company === company), [query.data, company]);
  const devices = useMemo(() => inCompany.filter((d) => !device || d.device_id === device), [inCompany, device]);
  const companies = [...new Set((query.data?.data ?? []).map((d) => d.company).filter(Boolean))].sort();
  const q = search.trim().toLowerCase();
  const matches = (...values: string[]) => (!q || values.some((v) => v.toLowerCase().includes(q))) && (!remote || REMOTE_TOOLS.test(values[0] ?? ""));

  const apps = useMemo(() => {
    const out = new Map<string, { publisher: string; on: { device: Device; version: string }[] }>();
    for (const device of devices) {
      for (const item of device.items) {
        const app = out.get(item.name) ?? { publisher: item.publisher, on: [] };
        app.on.push({ device, version: item.version });
        out.set(item.name, app);
      }
    }
    return [...out].sort((a, b) => a[0].localeCompare(b[0]));
  }, [devices]);
  const shown = apps.filter(([name, app]) => matches(name, app.publisher, ...app.on.map((o) => o.version)));
  const ids = new Set(devices.map((d) => d.device_id));
  const changes = (query.data?.changes ?? []).filter((c) => ids.has(c.device_id) && matches(c.name, c.host));

  const download = () => {
    const lines = [["company", "computer", "device", "windows", "software", "version"]];
    for (const [name, app] of shown) {
      for (const o of app.on) lines.push([o.device.company, o.device.host, o.device.device_id, o.device.os, name, o.version]);
    }
    const url = URL.createObjectURL(new Blob(["\ufeff" + lines.map((l) => l.map(cell).join(",")).join("\n")], { type: "text/csv" }));
    const a = document.createElement("a");
    a.href = url;
    a.download = "software.csv";
    a.click();
    URL.revokeObjectURL(url);
  };

  const head = (keys: string[]) => (
    <thead className="bg-muted/50 text-muted-foreground">
      <tr>
        {keys.map((k) => (
          <th key={k} className="px-3 py-2 text-start font-medium">
            {t(`software.columns.${k}`)}
          </th>
        ))}
      </tr>
    </thead>
  );

  return (
    <div className="space-y-4">
      <PageHeader title={t("software.title")} description={t("software.description")} />
      {query.isError ? (
        <ErrorState error={query.error} onRetry={() => void query.refetch()} />
      ) : query.isPending ? null : query.data.data.length === 0 ? (
        <EmptyState title={t("software.empty")} />
      ) : (
        <>
          <div className="flex flex-wrap items-center gap-3">
            <Input className="max-w-xs" value={search} onChange={(e) => setSearch(e.target.value)} placeholder={t("software.search")} aria-label={t("software.search")} />
            <select className="h-9 rounded-md border bg-background px-2 text-sm" value={company} onChange={(e) => {
              setCompany(e.target.value);
              setDevice("");
            }} aria-label={t("software.allCompanies")}>
              <option value="">{t("software.allCompanies")}</option>
              {companies.map((c) => (
                <option key={c} value={c}>
                  {c}
                </option>
              ))}
            </select>
            <select className="h-9 rounded-md border bg-background px-2 text-sm" value={device} onChange={(e) => setDevice(e.target.value)} aria-label={t("software.allDevices")}>
              <option value="">{t("software.allDevices")}</option>
              {inCompany.map((d) => (
                <option key={d.device_id} value={d.device_id}>
                  {d.host || d.device_id} ({d.device_id})
                </option>
              ))}
            </select>
            <label className="flex items-center gap-2 text-sm">
              <input type="checkbox" checked={remote} onChange={(e) => setRemote(e.target.checked)} />
              {t("software.remote")}
            </label>
            <Button variant="outline" onClick={() => setChangesView(!changesView)}>
              {t(changesView ? "software.showAll" : "software.showChanges")}
            </Button>
            {!changesView && (
              <Button variant="outline" onClick={download}>
                {t("software.csv")}
              </Button>
            )}
          </div>
          <div className="overflow-x-auto rounded-lg border">
            {changesView ? (
              <table className="w-full text-sm">
                {head(["time", "computer", "name", "change"])}
                <tbody>
                  {changes.map((c, i) => (
                    <tr key={`${c.at}-${i}`} className="border-t">
                      <td className="px-3 py-2 whitespace-nowrap">
                        <RelativeTime iso={c.at} />
                      </td>
                      <td className="px-3 py-2">{c.host || c.device_id}</td>
                      <td className="px-3 py-2">{c.name}</td>
                      <td className="px-3 py-2">
                        {c.old_version === null
                          ? `${t("software.installed")} ${c.new_version ?? ""}`
                          : c.new_version === null
                            ? `${t("software.removed")} ${c.old_version}`
                            : `${c.old_version} → ${c.new_version}`}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            ) : (
              <table className="w-full text-sm">
                {head(["name", "publisher", "versions", "devices"])}
                <tbody>
                  {shown.map(([name, app]) => (
                    <Fragment key={name}>
                      <tr className="border-t">
                        <td className="px-3 py-2">
                          <button type="button" className="text-start font-medium hover:underline" aria-expanded={open === name} onClick={() => setOpen(open === name ? "" : name)}>
                            {name}
                          </button>
                        </td>
                        <td className="px-3 py-2">{app.publisher}</td>
                        <td className="px-3 py-2">{[...new Set(app.on.map((o) => o.version).filter(Boolean))].join("، ")}</td>
                        <td className="px-3 py-2">{app.on.length}</td>
                      </tr>
                      {open === name && (
                        <tr className="border-t bg-muted/30">
                          <td colSpan={4} className="px-3 py-2">
                            <ul>
                              {app.on.map((o) => (
                                <li key={`${o.device.device_id}-${o.version}`}>
                                  {o.device.host || o.device.device_id} · {o.device.company || "—"} · {o.version || "—"} · {o.device.os}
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
            )}
          </div>
        </>
      )}
    </div>
  );
}
