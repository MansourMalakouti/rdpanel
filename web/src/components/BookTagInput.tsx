import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { useTranslation } from "react-i18next";

import { addressBooksApi, bookKeys } from "@/api/addressBooks";
import { TagChip } from "@/components/common";
import { DEFAULT_TAG_COLOR } from "@/lib/argb";
import { cn } from "@/lib/utils";

/**
 * Tag picker/creator for an address book: displays existing book tags as clickable
 * chips, highlights matches as you type, and commits new tags on Enter, comma, or blur.
 */
export function BookTagInput({
  bookId,
  value,
  onChange,
  id,
  disabled = false,
}: {
  bookId: number | null;
  value: string[];
  onChange: (next: string[]) => void;
  id?: string;
  disabled?: boolean;
}) {
  const { t } = useTranslation();
  const [draft, setDraft] = useState("");
  const tags = useQuery({
    queryKey: bookKeys.tags(bookId ?? 0),
    queryFn: () => addressBooksApi.tags(bookId!),
    enabled: bookId != null,
  });

  const existing = tags.data?.items ?? [];
  const q = draft.trim().toLowerCase();
  const visibleExisting = q ? existing.filter((tag) => tag.name.toLowerCase().includes(q) || value.includes(tag.name)) : existing;

  const commit = (raw: string) => {
    const parts = raw
      .split(",")
      .map((s) => s.trim())
      .filter(Boolean);
    if (parts.length === 0) return;
    const next = [...value];
    for (const p of parts) {
      if (!next.includes(p)) next.push(p);
    }
    onChange(next);
    setDraft("");
  };

  const toggle = (name: string) => {
    if (disabled) return;
    onChange(value.includes(name) ? value.filter((x) => x !== name) : [...value, name]);
  };

  return (
    <div className={cn("ui-control flex min-h-9 flex-wrap items-center gap-1.5 rounded-md border bg-background/80 px-2 py-1.5", disabled && "pointer-events-none opacity-60")}>
      {visibleExisting.map((tag) => {
        const on = value.includes(tag.name);
        return (
          <button
            key={tag.id}
            type="button"
            disabled={disabled}
            aria-pressed={on}
            onClick={() => toggle(tag.name)}
            className={cn("rounded-full transition-opacity", !on && "opacity-45 grayscale hover:opacity-85")}
          >
            <TagChip name={tag.name} color={tag.color_argb} />
          </button>
        );
      })}
      {value
        .filter((n) => !existing.some((x) => x.name === n))
        .map((n) => (
          <TagChip key={n} name={n} color={DEFAULT_TAG_COLOR} onRemove={disabled ? undefined : () => onChange(value.filter((x) => x !== n))} />
        ))}
      <input
        id={id}
        disabled={disabled}
        value={draft}
        onChange={(e) => setDraft(e.target.value)}
        className="min-w-[6rem] flex-1 bg-transparent text-sm outline-none placeholder:text-muted-foreground"
        placeholder={t("books.addTag")}
        onKeyDown={(e) => {
          if (e.key === "Enter" || e.key === ",") {
            if (draft.trim()) {
              e.preventDefault();
              commit(draft);
            }
          } else if (e.key === "Backspace" && !draft && value.length > 0) {
            onChange(value.slice(0, -1));
          }
        }}
        onBlur={() => {
          if (draft.trim()) commit(draft);
        }}
      />
    </div>
  );
}
