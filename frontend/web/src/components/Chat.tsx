import { useEffect, useRef, useState, type FormEvent } from "react";
import { useTranslation } from "react-i18next";
import type { Message } from "../api";
import { fmtRelativeDay, fmtTime, ymd } from "../time";
import { Button, ErrorText, Textarea, cx } from "./ui";

/** Matches the API limit. */
const MAX_MESSAGE = 1000;

/**
 * A booking's chat (#11): messages oldest first, mine on the right, and a box
 * to write a new one. Times are in the master's time zone on both sides.
 */
export function ChatThread({
  messages,
  me,
  tz,
  empty,
  onSend,
  sending,
  error,
}: {
  messages: Message[];
  me: Message["author"];
  tz: string;
  empty: string;
  onSend: (body: string) => Promise<unknown>;
  sending: boolean;
  error: unknown;
}) {
  const { t } = useTranslation();
  const [text, setText] = useState("");
  const end = useRef<HTMLDivElement>(null);
  const today = ymd(new Date(), tz);
  const last = messages.at(-1)?.id;

  // Keep the newest message in view as messages come.
  useEffect(() => {
    if (last) end.current?.scrollIntoView({ block: "nearest" });
  }, [last]);

  async function submit(e: FormEvent) {
    e.preventDefault();
    if (!text.trim()) return;
    try {
      await onSend(text.trim());
      setText("");
    } catch {
      // The error shows under the box; the text stays to try again.
    }
  }

  return (
    <div className="flex flex-col gap-3">
      {messages.length === 0 && <p className="text-[15px] text-muted">{empty}</p>}
      <ol className="flex flex-col gap-2" aria-live="polite">
        {messages.map((m, i) => {
          const mine = m.author === me;
          const day = ymd(new Date(m.created_at), tz);
          const newDay = i === 0 || ymd(new Date(messages[i - 1].created_at), tz) !== day;
          return (
            <li key={m.id} className="flex flex-col">
              {newDay && (
                <span className="self-center py-1 text-xs text-muted first-letter:uppercase">{fmtRelativeDay(day, today)}</span>
              )}
              <div
                className={cx(
                  "max-w-[85%] rounded-2xl px-3.5 py-2.5 text-[15px] leading-snug whitespace-pre-line break-words",
                  mine ? "self-end rounded-br-md bg-ink text-paper" : "self-start rounded-bl-md bg-surface",
                )}
              >
                {m.body}
              </div>
              <span className={cx("px-1 pt-0.5 text-[11px] text-muted", mine ? "self-end" : "self-start")}>
                {fmtTime(m.created_at, tz)}
                {mine && m.read_at && ` · ${t("chat_read")}`}
              </span>
            </li>
          );
        })}
      </ol>
      <div ref={end} />
      <form onSubmit={submit} className="flex flex-col gap-2">
        <Textarea
          rows={2}
          maxLength={MAX_MESSAGE}
          aria-label={t("chat_placeholder")}
          placeholder={t("chat_placeholder")}
          value={text}
          onChange={(e) => setText(e.target.value)}
          onKeyDown={(e) => {
            // Ctrl/Cmd+Enter sends; plain Enter makes a new line, as on a phone.
            if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) submit(e);
          }}
        />
        <ErrorText error={error} />
        <Button type="submit" variant="dark" disabled={sending || !text.trim()} className="self-end">
          {t("chat_send")}
        </Button>
      </form>
    </div>
  );
}
