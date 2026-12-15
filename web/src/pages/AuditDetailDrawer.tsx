import { ArrowDownToLine, ArrowUpFromLine } from "lucide-react";
import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";

import type { Schemas } from "@/api/client";
import { CopyButton, KeyValue, Mono, RelativeTime } from "@/components";
import { Badge } from "@/components/ui/badge";
import { Sheet, SheetBody, SheetContent, SheetDescription, SheetHeader, SheetTitle } from "@/components/ui/sheet";
import { formatDateTime, formatDuration } from "@/lib/format";
import { ConnTypeBadge } from "@/pages/devices/DeviceDrawer";

export type AuditKind = "connections" | "files" | "alarms" | "logins" | "admin" | "agents";

export type AuditEntry =
  | Schemas["ConnectionAudit"]
  | Schemas["FileTransferAudit"]
  | Schemas["AlarmAudit"]
  | Schemas["LoginEvent"]
  | Schemas["AdminAuditEvent"]
  | Schemas["AgentAuditEntry"];

function entryTimestamp(kind: AuditKind, entry: AuditEntry): string {
  switch (kind) {
    case "connections":
      return (entry as Schemas["ConnectionAudit"]).started_at;
    case "agents":
      return (entry as Schemas["AgentAuditEntry"]).occurred_at;
    default:
      return (entry as Schemas["FileTransferAudit"] | Schemas["AlarmAudit"] | Schemas["LoginEvent"] | Schemas["AdminAuditEvent"]).created_at;
  }
}

function MonoValue({ value }: { value: string | number | null | undefined }) {
  if (value === null || value === undefined || value === "") return <span className="text-muted-foreground">—</span>;
  return <Mono className="break-all text-xs">{String(value)}</Mono>;
}

function PreValue({ value, mono = false }: { value: string | null | undefined; mono?: boolean }) {
  if (!value) return <span className="text-muted-foreground">—</span>;
  return (
    <pre
      className={
        mono
          ? "max-h-48 overflow-auto whitespace-pre-wrap break-all rounded-md border bg-muted/40 p-2 font-mono text-xs"
          : "max-h-48 overflow-auto whitespace-pre-wrap break-words rounded-md border bg-muted/40 p-2 font-sans text-sm"
      }
    >
      {value}
    </pre>
  );
}

function JsonBlock({ value }: { value: Record<string, unknown> | undefined }) {
  if (!value || Object.keys(value).length === 0) return <span className="text-muted-foreground">—</span>;
  return (
    <pre className="max-h-64 overflow-auto whitespace-pre-wrap break-all rounded-md border bg-muted/40 p-2.5 font-mono text-xs">
      {JSON.stringify(value, null, 2)}
    </pre>
  );
}

function TimeValue({ iso, lang }: { iso: string | null | undefined; lang: string }) {
  if (!iso) return <span className="text-muted-foreground">—</span>;
  return (
    <span className="inline-flex flex-wrap items-center gap-x-2">
      <span>{formatDateTime(iso, lang)}</span>
      <span className="text-xs text-muted-foreground">
        (<RelativeTime iso={iso} />)
      </span>
    </span>
  );
}

export function AuditDetailDrawer({
  kind,
  entry,
  onClose,
}: {
  kind: AuditKind;
  entry: AuditEntry | null;
  onClose: () => void;
}) {
  const { t, i18n } = useTranslation();
  const open = entry !== null;

  const buildItems = (): [ReactNode, ReactNode][] => {
    if (!entry) return [];
    switch (kind) {
      case "connections": {
        const r = entry as Schemas["ConnectionAudit"];
        return [
          [t("audit.detail.guid"), <MonoValue key="guid" value={r.guid} />],
          [t("audit.device"), <MonoValue key="dev" value={r.device_rustdesk_id} />],
          [t("audit.detail.deviceId"), <MonoValue key="devId" value={r.device_id} />],
          [t("devices.alias"), r.device_alias || "—"],
          [t("audit.detail.controllerName"), r.controller_name || "—"],
          [t("audit.detail.controllerId"), <MonoValue key="ctrlId" value={r.controller_rustdesk_id} />],
          [t("audit.detail.controllerIp"), <MonoValue key="ctrlIp" value={r.controller_ip} />],
          [t("audit.type"), <ConnTypeBadge key="type" type={r.conn_type} />],
          [t("audit.session"), <MonoValue key="sess" value={r.session_id} />],
          [t("audit.detail.startedAt"), <TimeValue key="start" iso={r.started_at} lang={i18n.language} />],
          [
            t("audit.detail.endedAt"),
            r.ended_at ? <TimeValue key="end" iso={r.ended_at} lang={i18n.language} /> : <Badge key="active" variant="success">{t("audit.active")}</Badge>,
          ],
          [t("audit.duration"), r.ended_at ? formatDuration(r.started_at, r.ended_at) : t("audit.active")],
          [t("audit.note"), <PreValue key="note" value={r.note} />],
        ];
      }
      case "files": {
        const r = entry as Schemas["FileTransferAudit"];
        return [
          [t("audit.time"), <TimeValue key="time" iso={r.created_at} lang={i18n.language} />],
          [t("audit.device"), <MonoValue key="dev" value={r.device_rustdesk_id} />],
          [t("audit.detail.deviceId"), <MonoValue key="devId" value={r.device_id} />],
          [t("devices.alias"), r.device_alias || "—"],
          [t("audit.detail.controllerName"), r.controller_name || "—"],
          [t("audit.detail.controllerId"), <MonoValue key="ctrlId" value={r.controller_rustdesk_id} />],
          [t("audit.detail.controllerIp"), <MonoValue key="ctrlIp" value={r.controller_ip} />],
          [
            t("audit.direction"),
            <span key="dir" className="inline-flex items-center gap-1">
              {r.direction === 0 ? <ArrowDownToLine className="h-3.5 w-3.5" /> : <ArrowUpFromLine className="h-3.5 w-3.5" />}
              {t(`audit.dir.${r.direction}`)}
            </span>,
          ],
          [t("audit.detail.isFile"), r.is_file ? t("audit.detail.file") : t("audit.detail.directory")],
          [t("audit.detail.fileCount"), String(r.file_count)],
          [t("audit.path"), <PreValue key="path" value={r.path} mono />],
          [t("audit.info"), <JsonBlock key="info" value={r.info} />],
        ];
      }
      case "alarms": {
        const r = entry as Schemas["AlarmAudit"];
        return [
          [t("audit.time"), <TimeValue key="time" iso={r.created_at} lang={i18n.language} />],
          [t("audit.device"), <MonoValue key="dev" value={r.device_rustdesk_id} />],
          [t("audit.detail.deviceId"), <MonoValue key="devId" value={r.device_id} />],
          [
            t("audit.alarmType"),
            <Badge key="alarm" variant="destructive" className="font-normal">
              {t(`audit.alarm.${r.alarm_type}`, { defaultValue: t("audit.alarm.unknown", { type: r.alarm_type }) })}
            </Badge>,
          ],
          [t("audit.detail.connId"), <MonoValue key="connId" value={r.conn_id} />],
          [t("audit.ip"), <MonoValue key="ip" value={r.ip} />],
          [t("audit.info"), <JsonBlock key="info" value={r.info} />],
        ];
      }
      case "logins": {
        const r = entry as Schemas["LoginEvent"];
        return [
          [t("audit.time"), <TimeValue key="time" iso={r.created_at} lang={i18n.language} />],
          [t("audit.user"), r.user ? `${r.user.username} (#${r.user.id})` : "—"],
          [t("audit.detail.usernameAttempted"), r.username_attempted || "—"],
          [
            t("audit.result"),
            r.result === "success" ? (
              <Badge key="res" variant="success">{t("audit.success")}</Badge>
            ) : (
              <Badge key="res" variant="destructive">{t("audit.failure")}</Badge>
            ),
          ],
          [
            t("audit.detail.failureReason"),
            r.failure_reason ? t(`audit.reason.${r.failure_reason}`, { defaultValue: r.failure_reason }) : "—",
          ],
          [t("audit.method"), t(`audit.methods.${r.method}`)],
          [t("audit.detail.provider"), r.provider_slug || "—"],
          [t("audit.client"), t(`audit.clientKind.${r.client_kind}`)],
          [t("audit.detail.platform"), r.platform || "—"],
          [t("audit.device"), <MonoValue key="dev" value={r.device_rustdesk_id} />],
          [t("audit.ip"), <MonoValue key="ip" value={r.ip} />],
          [t("audit.detail.userAgent"), <PreValue key="ua" value={r.user_agent} mono />],
        ];
      }
      case "admin": {
        const r = entry as Schemas["AdminAuditEvent"];
        return [
          [t("audit.time"), <TimeValue key="time" iso={r.created_at} lang={i18n.language} />],
          [t("audit.actor"), r.actor_name],
          [t("audit.detail.actorId"), <MonoValue key="actorId" value={r.actor_user_id} />],
          [t("audit.detail.actorIp"), <MonoValue key="actorIp" value={r.actor_ip} />],
          [t("audit.action"), <Badge key="action" variant="outline" className="font-mono font-normal">{r.action}</Badge>],
          [t("audit.detail.targetType"), r.target_type || "—"],
          [t("audit.detail.targetId"), <MonoValue key="targetId" value={r.target_id} />],
          [t("audit.detail.targetLabel"), r.target_label ? <span key="label" className="break-all">{r.target_label}</span> : "—"],
          [t("audit.details"), <JsonBlock key="details" value={r.details} />],
        ];
      }
      case "agents": {
        const r = entry as Schemas["AgentAuditEntry"];
        return [
          [t("audit.detail.eventId"), <MonoValue key="evId" value={r.event_id} />],
          [t("audit.agent"), r.user_name],
          [t("audit.detail.userId"), <MonoValue key="uId" value={r.user_id} />],
          [t("audit.actor"), r.actor || "—"],
          [t("audit.tool"), <Badge key="tool" variant="outline" className="font-mono font-normal">{r.tool}</Badge>],
          [t("audit.detail.level"), r.level || "—"],
          [
            t("audit.decision"),
            r.decision ? (
              <Badge key="dec" variant={r.decision === "allow" ? "secondary" : r.decision === "deny" ? "destructive" : "outline"}>
                {t(`audit.decisions.${r.decision}`, { defaultValue: r.decision })}
              </Badge>
            ) : (
              "—"
            ),
          ],
          [t("audit.detail.approvedBy"), r.approved_by || "—"],
          [t("audit.detail.occurredAt"), <TimeValue key="occ" iso={r.occurred_at} lang={i18n.language} />],
          [t("audit.detail.receivedAt"), <TimeValue key="rec" iso={r.received_at} lang={i18n.language} />],
          [
            t("audit.targets"),
            r.targets.length > 0 ? (
              <div key="targets" className="flex flex-wrap gap-1">
                {r.targets.map((id) => (
                  <Mono key={id} className="break-all rounded bg-muted px-1.5 py-0.5 text-xs">
                    {id}
                  </Mono>
                ))}
              </div>
            ) : (
              "—"
            ),
          ],
          [
            t("audit.detail.error"),
            r.error ? (
              <pre key="err" className="max-h-48 overflow-auto whitespace-pre-wrap break-all rounded-md border border-destructive/30 bg-destructive/10 p-2.5 font-mono text-xs text-destructive">
                {r.error}
              </pre>
            ) : (
              "—"
            ),
          ],
          [t("audit.detail.rawRecord"), <JsonBlock key="record" value={r.record} />],
        ];
      }
    }
  };

  const ts = entry ? entryTimestamp(kind, entry) : null;
  const rawJson = entry ? JSON.stringify(entry, null, 2) : "";

  return (
    <Sheet open={open} onOpenChange={(o) => !o && onClose()}>
      <SheetContent className="w-full sm:max-w-lg overflow-y-auto" closeLabel={t("common.close")} aria-describedby={undefined}>
        {entry && (
          <>
            <SheetHeader>
              <div className="flex items-start justify-between gap-2">
                <div className="min-w-0">
                  <SheetTitle>{t(`audit.tabs.${kind}`)}</SheetTitle>
                  <SheetDescription className="flex flex-wrap items-center gap-x-2 gap-y-1">
                    <Mono>#{entry.id}</Mono>
                    {ts && (
                      <>
                        <span>·</span>
                        <span>{formatDateTime(ts, i18n.language)}</span>
                      </>
                    )}
                  </SheetDescription>
                </div>
                <CopyButton value={rawJson} label={t("audit.detail.copyJson")} />
              </div>
            </SheetHeader>
            <SheetBody>
              <KeyValue items={buildItems()} />
            </SheetBody>
          </>
        )}
      </SheetContent>
    </Sheet>
  );
}
