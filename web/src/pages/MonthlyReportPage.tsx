import { useQuery } from "@tanstack/react-query";
import { useMemo, useState } from "react";
import { createPortal } from "react-dom";
import { useTranslation } from "react-i18next";

import { api } from "@/api/client";
import { ErrorState, PageHeader } from "@/components";
import { Button } from "@/components/ui/button";

interface TimeRow {
  company: string;
  technician: string;
  sessions: number;
  seconds: number;
}
interface Rating {
  company: string;
  stars: number;
  created_at: string;
}
interface Device {
  device_id: string;
  company: string;
  host: string;
  checks: string;
  updated_at: string;
}
interface Check {
  title: string;
  value: string;
  level: string;
}

interface Ticket {
  number: string;
  title: string;
  state: string;
  close_at: string | null;
}

const STATES: Record<string, string> = { new: "جدید", open: "باز", closed: "بسته‌شده", "pending reminder": "در انتظار", "pending close": "در انتظار بستن" };

const persian = new Intl.DateTimeFormat("en-US-u-ca-persian", { day: "numeric" });
const monthName = new Intl.DateTimeFormat("fa-IR-u-ca-persian", { month: "long", year: "numeric" });
const fa = (n: number) => n.toLocaleString("fa-IR");
const dayOfMonth = (d: Date) => Number(persian.formatToParts(d).find((p) => p.type === "day")?.value ?? 1);

/** The last 12 Jalali months, newest first; `to` is exclusive. */
function jalaliMonths() {
  const out: { from: Date; to: Date; label: string }[] = [];
  const now = new Date();
  let to = new Date(now.getFullYear(), now.getMonth(), now.getDate() + 1);
  let inside = new Date(now.getFullYear(), now.getMonth(), now.getDate(), 12);
  for (let i = 0; i < 12; i++) {
    const from = new Date(inside.getFullYear(), inside.getMonth(), inside.getDate() - dayOfMonth(inside) + 1);
    out.push({ from, to, label: monthName.format(inside) });
    to = from;
    inside = new Date(from.getFullYear(), from.getMonth(), from.getDate() - 1, 12);
  }
  return out;
}

const duration = (s: number) => {
  const minutes = Math.round(s / 60);
  return `${fa(Math.floor(minutes / 60))} ساعت و ${fa(minutes % 60)} دقیقه`;
};

function issues(raw: string): Check[] {
  try {
    const v: unknown = JSON.parse(raw);
    return Array.isArray(v) ? (v as Check[]).filter((c) => c.level === "warn" || c.level === "bad") : [];
  } catch {
    return [];
  }
}

export function MonthlyReportPage() {
  const { t } = useTranslation();
  const months = useMemo(jalaliMonths, []);
  const [month, setMonth] = useState(1);
  const [company, setCompany] = useState("");
  const { from, to, label } = months[month] ?? months[0]!;

  const time = useQuery({
    queryKey: ["arina-report", from.toISOString(), to.toISOString()],
    queryFn: () => api.request<{ data: TimeRow[] }>(`/arina/report?${new URLSearchParams({ from: from.toISOString(), to: to.toISOString() }).toString()}`),
  });
  const ratings = useQuery({ queryKey: ["arina-ratings"], queryFn: () => api.request<{ data: Rating[] }>("/arina/ratings") });
  const inventory = useQuery({ queryKey: ["arina-inventory"], queryFn: () => api.request<{ data: Device[] }>("/arina/inventory") });

  const tickets = useQuery({
    queryKey: ["arina-tickets", company, from.toISOString(), to.toISOString()],
    enabled: !!company,
    queryFn: () => api.request<{ configured: boolean; data: Ticket[] }>(`/arina/tickets?${new URLSearchParams({ company, from: from.toISOString(), to: to.toISOString() }).toString()}`),
  });
  const ticketRows = tickets.data?.data ?? [];

  const companies = [...new Set([...(time.data?.data ?? []), ...(inventory.data?.data ?? [])].map((r) => r.company).filter(Boolean))].sort();
  const rows = (time.data?.data ?? []).filter((r) => r.company === company);
  const scores = (ratings.data?.data ?? []).filter((r) => r.company === company && new Date(r.created_at) >= from && new Date(r.created_at) < to);
  const devices = (inventory.data?.data ?? []).filter((d) => d.company === company);
  const attention = devices.map((d) => ({ ...d, issues: issues(d.checks) })).filter((d) => d.issues.length > 0);
  const failed = [time, ratings, inventory, tickets].find((q) => q.isError);
  const ready = !!company && [time, ratings, inventory].every((q) => q.isSuccess) && !tickets.isPending;

  const report = (
    <div dir="rtl" lang="fa" className="space-y-4 text-sm" style={{ fontFamily: "Vazirmatn, Tahoma, sans-serif" }}>
      <header className="border-b pb-2">
        <h2 className="text-lg font-bold">گزارش ماهانه پشتیبانی آرینت</h2>
        <p>
          {company} — {label}
        </p>
      </header>
      <p>
        تعداد اتصال: <strong>{fa(rows.reduce((s, r) => s + r.sessions, 0))}</strong> · زمان پشتیبانی:{" "}
        <strong>{duration(rows.reduce((s, r) => s + r.seconds, 0))}</strong> · رضایت:{" "}
        <strong>
          {scores.length
            ? `${(scores.reduce((s, r) => s + r.stars, 0) / scores.length).toLocaleString("fa-IR", { maximumFractionDigits: 1 })} از ۵ (${fa(scores.length)} نظر)`
            : "نظری ثبت نشده"}
        </strong>
      </p>
      {rows.length > 0 && (
        <table className="w-full border-collapse">
          <thead>
            <tr>
              {["کارشناس", "تعداد اتصال", "زمان"].map((h) => (
                <th key={h} className="border px-2 py-1 text-start">
                  {h}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {rows.map((r) => (
              <tr key={r.technician}>
                <td className="border px-2 py-1">{r.technician || "—"}</td>
                <td className="border px-2 py-1">{fa(r.sessions)}</td>
                <td className="border px-2 py-1">{duration(r.seconds)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {tickets.data?.configured && (
        <section className="space-y-2">
          <h3 className="font-bold">
            تیکت‌های ثبت‌شده در این ماه: {fa(ticketRows.length)}، بسته‌شده: {fa(ticketRows.filter((k) => k.close_at).length)}
          </h3>
          {ticketRows.length > 0 && (
            <table className="w-full border-collapse">
              <thead>
                <tr>
                  {["شماره", "عنوان", "وضعیت"].map((h) => (
                    <th key={h} className="border px-2 py-1 text-start">
                      {h}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {ticketRows.map((k) => (
                  <tr key={k.number}>
                    <td className="border px-2 py-1">{k.number}</td>
                    <td className="border px-2 py-1">
                      <bdi>{k.title}</bdi>
                    </td>
                    <td className="border px-2 py-1">{STATES[k.state] ?? k.state}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </section>
      )}
      <section className="space-y-2">
        <h3 className="font-bold">
          وضعیت فعلی سیستم‌ها: {fa(devices.length)} دستگاه، {fa(attention.length)} نیازمند توجه
        </h3>
        {attention.map((d) => (
          <div key={d.device_id} className="break-inside-avoid">
            <strong>{d.host || d.device_id}</strong>
            <ul className="list-inside list-disc">
              {d.issues.map((c, i) => (
                <li key={i}>
                  {c.title}: <bdi>{c.value}</bdi>
                </li>
              ))}
            </ul>
          </div>
        ))}
      </section>
    </div>
  );

  return (
    <div className="space-y-4">
      <PageHeader title={t("monthlyReport.title")} description={t("monthlyReport.description")} />
      <div className="flex flex-wrap items-end gap-3">
        <label className="space-y-1 text-sm">
          <span className="block">{t("monthlyReport.company")}</span>
          <select className="h-9 rounded-md border bg-background px-2" value={company} onChange={(e) => setCompany(e.target.value)}>
            <option value="">—</option>
            {companies.map((c) => (
              <option key={c} value={c}>
                {c}
              </option>
            ))}
          </select>
        </label>
        <label className="space-y-1 text-sm">
          <span className="block">{t("monthlyReport.month")}</span>
          <select className="h-9 rounded-md border bg-background px-2" value={month} onChange={(e) => setMonth(Number(e.target.value))}>
            {months.map((m, i) => (
              <option key={m.label} value={i}>
                {m.label}
              </option>
            ))}
          </select>
        </label>
        <Button disabled={!ready} onClick={() => window.print()}>
          {t("monthlyReport.print")}
        </Button>
      </div>
      {failed && <ErrorState error={failed.error} onRetry={() => void failed.refetch()} />}
      {ready && (
        <>
          <div className="rounded-lg border bg-card p-4">{report}</div>
          {createPortal(<div className="arina-print">{report}</div>, document.body)}
        </>
      )}
    </div>
  );
}
