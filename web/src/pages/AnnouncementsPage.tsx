import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useTranslation } from "react-i18next";

import { api } from "@/api/client";
import { EmptyState, ErrorState, PageHeader, useToastError } from "@/components";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

interface Banner {
  id: number;
  title: string;
  active: boolean;
  starts_at: string | null;
  ends_at: string | null;
}

const MAX_BYTES = 2 * 1024 * 1024;

const toBase64 = (file: File) =>
  new Promise<string>((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(String(reader.result).split(",")[1] ?? "");
    reader.onerror = () => reject(new Error("read failed"));
    reader.readAsDataURL(file);
  });

const iso = (local: string) => (local ? new Date(local).toISOString() : null);

export function AnnouncementsPage() {
  const { t } = useTranslation();
  const toastError = useToastError();
  const qc = useQueryClient();
  const [title, setTitle] = useState("");
  const [file, setFile] = useState<File | null>(null);
  const [starts, setStarts] = useState("");
  const [ends, setEnds] = useState("");
  const [inputKey, setInputKey] = useState(0);
  const query = useQuery({ queryKey: ["arina-banners"], queryFn: () => api.request<{ data: Banner[] }>("/arina/banners") });
  const refresh = () => qc.invalidateQueries({ queryKey: ["arina-banners"] });

  const create = useMutation({
    mutationFn: async (image: File) =>
      api.request("/arina/banners", {
        method: "POST",
        body: { title, image: await toBase64(image), starts_at: iso(starts), ends_at: iso(ends) },
      }),
    onSuccess: () => {
      setTitle("");
      setFile(null);
      setStarts("");
      setEnds("");
      setInputKey((k) => k + 1);
      void refresh();
    },
    onError: toastError,
  });
  const toggle = useMutation({
    mutationFn: (b: Banner) => api.request(`/arina/banners/${b.id}`, { method: "PATCH", body: { active: !b.active } }),
    onSuccess: refresh,
    onError: toastError,
  });
  const remove = useMutation({
    mutationFn: (id: number) => api.request(`/arina/banners/${id}`, { method: "DELETE" }),
    onSuccess: refresh,
    onError: toastError,
  });

  const rows = query.data?.data ?? [];
  const tooBig = !!file && file.size > MAX_BYTES;
  const date = (v: string | null) => (v ? new Date(v).toLocaleString() : "—");

  return (
    <div className="space-y-4">
      <PageHeader title={t("announcements.title")} description={t("announcements.description")} />
      <div className="grid gap-3 rounded-lg border bg-card p-4 sm:grid-cols-2">
        <label className="space-y-1 text-sm">
          <span>{t("announcements.image")}</span>
          <Input key={inputKey} type="file" accept="image/gif,image/png,image/jpeg" onChange={(e) => setFile(e.target.files?.[0] ?? null)} />
        </label>
        <label className="space-y-1 text-sm">
          <span>{t("announcements.name")}</span>
          <Input value={title} maxLength={100} onChange={(e) => setTitle(e.target.value)} />
        </label>
        <label className="space-y-1 text-sm">
          <span>{t("announcements.starts")}</span>
          <Input type="datetime-local" value={starts} onChange={(e) => setStarts(e.target.value)} />
        </label>
        <label className="space-y-1 text-sm">
          <span>{t("announcements.ends")}</span>
          <Input type="datetime-local" value={ends} onChange={(e) => setEnds(e.target.value)} />
        </label>
        <div className="flex items-center gap-3 sm:col-span-2">
          <Button disabled={!file || tooBig || create.isPending} onClick={() => file && create.mutate(file)}>
            {t("announcements.add")}
          </Button>
          {tooBig && <span className="text-sm text-destructive">{t("announcements.tooBig")}</span>}
        </div>
      </div>
      {query.isError ? (
        <ErrorState error={query.error} onRetry={() => void query.refetch()} />
      ) : query.isPending ? null : rows.length === 0 ? (
        <EmptyState title={t("announcements.empty")} />
      ) : (
        <div className="grid gap-3 md:grid-cols-2">
          {rows.map((b) => (
            <div key={b.id} className="space-y-2 rounded-lg border bg-card p-3">
              <img src={`/arina/banner/${b.id}`} alt={b.title} className="aspect-[3/1] w-full rounded object-cover" />
              <div className="font-medium">{b.title || "—"}</div>
              <div className="text-sm text-muted-foreground">
                {date(b.starts_at)} → {date(b.ends_at)}
              </div>
              <div className="flex gap-2">
                <Button variant="outline" size="sm" onClick={() => toggle.mutate(b)}>
                  {b.active ? t("announcements.hide") : t("announcements.show")}
                </Button>
                <Button variant="outline" size="sm" onClick={() => remove.mutate(b.id)}>
                  {t("announcements.delete")}
                </Button>
                {!b.active && <span className="self-center text-sm text-muted-foreground">{t("announcements.hidden")}</span>}
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
