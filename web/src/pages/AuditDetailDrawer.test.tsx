import { render, screen } from "@testing-library/react";
import { beforeAll, describe, expect, it, vi } from "vitest";

import type { Schemas } from "@/api/client";
import { TooltipProvider } from "@/components/ui/misc";
import { initI18n } from "@/i18n";
import { AuditDetailDrawer, type AuditEntry, type AuditKind } from "@/pages/AuditDetailDrawer";

beforeAll(async () => {
  localStorage.setItem("rdpanel-lang", "en");
  await initI18n();
});

function renderDrawer(kind: AuditKind, entry: AuditEntry | null) {
  return render(
    <TooltipProvider>
      <AuditDetailDrawer kind={kind} entry={entry} onClose={vi.fn()} />
    </TooltipProvider>,
  );
}

describe("AuditDetailDrawer", () => {
  it("renders nothing when entry is null", () => {
    renderDrawer("connections", null);
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });

  it("renders full untruncated details for a connections row", () => {
    const longNote = "Very long connection note ".repeat(8).trim();
    const row: Schemas["ConnectionAudit"] = {
      id: 42,
      guid: "conn-guid-9999-aaaa-bbbb",
      device_id: 7,
      device_rustdesk_id: "123456789",
      device_alias: "Workstation Alpha",
      controller_rustdesk_id: "987654321",
      controller_name: "Alice",
      controller_ip: "203.0.113.10",
      conn_type: 0,
      session_id: "1844674407370955161",
      note: longNote,
      started_at: "2026-01-15T10:00:00Z",
      ended_at: "2026-01-15T10:05:30Z",
    };

    renderDrawer("connections", row);

    expect(screen.getByRole("dialog")).toBeInTheDocument();
    expect(screen.getByText("#42")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Copy JSON" })).toBeInTheDocument();
    expect(screen.getByText("conn-guid-9999-aaaa-bbbb")).toBeInTheDocument();
    expect(screen.getByText("123456789")).toBeInTheDocument();
    expect(screen.getByText("Workstation Alpha")).toBeInTheDocument();
    expect(screen.getByText("Alice")).toBeInTheDocument();
    expect(screen.getByText("987654321")).toBeInTheDocument();
    expect(screen.getByText("203.0.113.10")).toBeInTheDocument();
    expect(screen.getByText("1844674407370955161")).toBeInTheDocument();
    expect(screen.getByText(longNote)).toBeInTheDocument();
  });

  it("renders full untruncated details for a files row", () => {
    const longPath = "/home/admin/very/deep/nested/directory/structure/with/a/long/archive-name-2026-01-15.tar.gz";
    const row: Schemas["FileTransferAudit"] = {
      id: 88,
      device_id: 12,
      device_rustdesk_id: "555666777",
      device_alias: "Build Server",
      controller_rustdesk_id: "111222333",
      controller_name: "Bob",
      controller_ip: "198.51.100.22",
      direction: 1,
      is_file: false,
      path: longPath,
      file_count: 14,
      info: {
        files: ["a.txt", "b.txt", "nested/c.log"],
        total_bytes: 409600,
      },
      created_at: "2026-01-15T11:30:00Z",
    };

    renderDrawer("files", row);

    expect(screen.getByText("#88")).toBeInTheDocument();
    expect(screen.getByText(longPath)).toBeInTheDocument();
    expect(screen.getByText("14")).toBeInTheDocument();
    expect(screen.getByText("Directory")).toBeInTheDocument();
    expect(screen.getByText(/nested\/c\.log/)).toBeInTheDocument();
    expect(screen.getByText(/409600/)).toBeInTheDocument();
  });

  it("renders full untruncated details for an admin row", () => {
    const row: Schemas["AdminAuditEvent"] = {
      id: 105,
      actor_user_id: 1,
      actor_name: "root-admin",
      actor_ip: "192.0.2.50",
      action: "device.strategy.update",
      target_type: "device_group",
      target_id: "grp-42",
      target_label: "Production Servers",
      details: {
        previous_strategy: "legacy-policy",
        next_strategy: "strict-zero-trust-policy",
        reason: "Quarterly compliance audit update",
      },
      created_at: "2026-01-15T12:00:00Z",
    };

    renderDrawer("admin", row);

    expect(screen.getByText("#105")).toBeInTheDocument();
    expect(screen.getByText("root-admin")).toBeInTheDocument();
    expect(screen.getByText("192.0.2.50")).toBeInTheDocument();
    expect(screen.getByText("device.strategy.update")).toBeInTheDocument();
    expect(screen.getByText("device_group")).toBeInTheDocument();
    expect(screen.getByText("grp-42")).toBeInTheDocument();
    expect(screen.getByText("Production Servers")).toBeInTheDocument();
    expect(screen.getByText(/strict-zero-trust-policy/)).toBeInTheDocument();
    expect(screen.getByText(/Quarterly compliance audit update/)).toBeInTheDocument();
  });

  it("renders full untruncated details for an agents row", () => {
    const row: Schemas["AgentAuditEntry"] = {
      id: 301,
      event_id: "evt-agent-abcdef1234567890",
      user_id: 9,
      user_name: "ops-agent",
      occurred_at: "2026-01-15T13:00:00Z",
      received_at: "2026-01-15T13:00:02Z",
      actor: "claude-mcp",
      tool: "exec_command",
      level: "high",
      decision: "allow",
      approved_by: "sec-lead",
      targets: ["100001", "100002", "100003", "100004", "100005"],
      error: "stderr: warning on 100005: disk almost full",
      record: {
        args: { command: "df -h /var/log" },
        output: { exit_code: 0, stdout: "/dev/sda1 95% /var/log" },
      },
    };

    renderDrawer("agents", row);

    expect(screen.getByText("#301")).toBeInTheDocument();
    expect(screen.getByText("evt-agent-abcdef1234567890")).toBeInTheDocument();
    expect(screen.getByText("ops-agent")).toBeInTheDocument();
    expect(screen.getByText("claude-mcp")).toBeInTheDocument();
    expect(screen.getByText("exec_command")).toBeInTheDocument();
    expect(screen.getByText("sec-lead")).toBeInTheDocument();
    for (const id of ["100001", "100002", "100003", "100004", "100005"]) {
      expect(screen.getByText(id)).toBeInTheDocument();
    }
    expect(screen.getByText("stderr: warning on 100005: disk almost full")).toBeInTheDocument();
    expect(screen.getByText(/df -h \/var\/log/)).toBeInTheDocument();
    expect(screen.getByText(/\/dev\/sda1 95% \/var\/log/)).toBeInTheDocument();
  });
});
