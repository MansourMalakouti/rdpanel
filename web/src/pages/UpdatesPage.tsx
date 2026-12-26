import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useTranslation } from "react-i18next";

import { api } from "@/api/client";
import { PageHeader, useToastError } from "@/components";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

export function UpdatesPage() {
  const { t } = useTranslation();
  const toastError = useToastError();
  const qc = useQueryClient();
  const [exe, setExe] = useState<File | null>(null);
  const [meta, setMeta] = useState<File | null>(null);
  const [sig, setSig] = useState<File | null>(null);
  const [round, setRound] = useState(0);
  const status = useQuery({ queryKey: ["arina-update"], queryFn: () => api.request<{ published: boolean; version: string; notes: string }>("/arina/update") });
  const publish = useMutation({
    mutationFn: async (files: { exe: File; meta: File; sig: File }) => {
      await api.request("/arina/update/installer", { method: "PUT", rawBody: files.exe, contentType: "application/octet-stream" });
      await api.request("/arina/update", { method: "POST", body: { metadata: await files.meta.text(), signature: await files.sig.text() } });
    },
    onSuccess: () => {
      setExe(null);
      setMeta(null);
      setSig(null);
      setRound((n) => n + 1);
      void qc.invalidateQueries({ queryKey: ["arina-update"] });
    },
    onError: toastError,
  });
  const link = `${window.location.origin}/download`;
  const fields = [
    ["installer", ".exe", setExe],
    ["metadata", ".json", setMeta],
    ["signature", ".sig", setSig],
  ] as const;

  return (
    <div className="space-y-4">
      <PageHeader title={t("updates.title")} description={t("updates.description")} />
      <div className="space-y-1 rounded-lg border bg-card p-4 text-sm">
        <div>
          {t("updates.current")}: <strong>{status.data?.published ? status.data.version : "—"}</strong>
        </div>
        {status.data?.notes && (
          <div className="whitespace-pre-line text-muted-foreground">
            {t("updates.notes")}: {status.data.notes}
          </div>
        )}
        <div>
          {t("updates.link")}:{" "}
          <a className="underline" href={link} target="_blank" rel="noreferrer">
            {link}
          </a>
        </div>
      </div>
      <div className="max-w-md space-y-3 rounded-lg border bg-card p-4">
        {fields.map(([key, accept, set]) => (
          <label key={`${key}-${round}`} className="block space-y-1 text-sm">
            <span>{t(`updates.${key}`)}</span>
            <Input type="file" accept={accept} onChange={(e) => set(e.target.files?.[0] ?? null)} />
          </label>
        ))}
        <Button disabled={!exe || !meta || !sig || publish.isPending} onClick={() => exe && meta && sig && publish.mutate({ exe, meta, sig })}>
          {t("updates.publish")}
        </Button>
      </div>
    </div>
  );
}
