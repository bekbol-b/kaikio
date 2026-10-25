import { NavLink, useLocation, useNavigate, useParams } from "react-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, type Chat } from "../../api";
import { ChatThread } from "../../components/Chat";
import { EmptyState, ErrorText, Icon, IconButton, PageTitle, Spinner, canGoBack, cx } from "../../components/ui";
import { fmtDayMonth, fmtRelativeDay, fmtTime, ymd } from "../../time";
import { useMaster } from "./CabinetLayout";

// Chats with clients about their bookings (#11): the list, and one chat.

export default function ChatsPage() {
  const { t } = useTranslation();
  const tz = useMaster().timezone;
  const chats = useQuery({ queryKey: ["chats"], queryFn: api.chats, refetchInterval: 30_000 });
  const today = ymd(new Date(), tz);
  return (
    <>
      <PageTitle>{t("chats_title")}</PageTitle>
      <div className="flex flex-col px-5 pt-2">
        <ErrorText error={chats.error} />
        {chats.isPending && <Spinner />}
        {chats.data?.length === 0 && <EmptyState>{t("chats_empty")}</EmptyState>}
        {chats.data?.map((c) => (
          <NavLink
            key={c.booking_id}
            to={`/messages/${c.booking_id}`}
            state={c}
            className={({ isActive }) =>
              cx("flex items-center gap-3 border-b border-line py-3.5 lg:rounded-xl lg:px-3", isActive && "lg:bg-chip")
            }
          >
            <span className="flex min-w-0 flex-1 flex-col gap-0.5">
              <span className="flex items-baseline justify-between gap-2">
                <span className={cx("truncate text-base", c.unread > 0 && "font-medium")}>{c.client_name}</span>
                <span className="shrink-0 text-xs text-muted">
                  {ymd(new Date(c.last_at), tz) === today
                    ? fmtTime(c.last_at, tz)
                    : fmtRelativeDay(ymd(new Date(c.last_at), tz), today)}
                </span>
              </span>
              <span className="truncate text-[13px] text-muted">
                {c.service_name} · {fmtDayMonth(c.starts_at, tz)}, {fmtTime(c.starts_at, tz)}
              </span>
              <span className={cx("truncate text-sm", c.unread > 0 ? "text-ink" : "text-muted")}>
                {c.last_author === "master" && `${t("chat_you")}: `}
                {c.last_body}
              </span>
            </span>
            {c.unread > 0 ? (
              <span className="flex h-[22px] min-w-[22px] items-center justify-center rounded-full bg-danger px-1.5 text-xs text-paper">
                {c.unread}
              </span>
            ) : (
              <Icon name="next" size={16} className="text-faint" strokeWidth={2} />
            )}
          </NavLink>
        ))}
      </div>
    </>
  );
}

/** One booking's chat; the header comes from the chat list or the booking that opened it. */
export function ChatPage() {
  const { t } = useTranslation();
  const tz = useMaster().timezone;
  const id = Number(useParams().id);
  const navigate = useNavigate();
  const qc = useQueryClient();
  const passed = useLocation().state as Partial<Chat> | null;
  const chats = useQuery({ queryKey: ["chats"], queryFn: api.chats });
  const info = chats.data?.find((c) => c.booking_id === id) ?? passed;
  const key = ["booking-messages", id];
  const messages = useQuery({
    queryKey: key,
    queryFn: async () => {
      const list = await api.bookingMessages(id);
      // Opening the chat read the client's messages: the badge goes down.
      qc.invalidateQueries({ queryKey: ["chats"] });
      return list;
    },
    refetchInterval: 10_000,
  });
  const send = useMutation({
    mutationFn: (body: string) => api.sendBookingMessage(id, body),
    onSuccess: () => qc.invalidateQueries({ queryKey: key }),
  });

  return (
    <>
      <div className="flex items-center gap-3 px-5 pt-4">
        <IconButton
          icon="back"
          label={t("back")}
          onClick={() => (canGoBack() ? navigate(-1) : navigate("/messages"))}
          className="lg:hidden"
        />
        <div className="flex min-w-0 flex-col">
          <span className="truncate text-lg">{info?.client_name ?? t("chats_title")}</span>
          {info?.service_name && info.starts_at && (
            <span className="truncate text-[13px] text-muted">
              {info.service_name} · {fmtDayMonth(info.starts_at, tz)}, {fmtTime(info.starts_at, tz)}
            </span>
          )}
        </div>
      </div>
      <div className="px-5 pt-5">
        {messages.isPending ? (
          <Spinner />
        ) : (
          <ChatThread
            messages={messages.data ?? []}
            me="master"
            tz={tz}
            empty={t("chat_empty_master")}
            onSend={(body) => send.mutateAsync(body)}
            sending={send.isPending}
            error={send.error ?? messages.error}
          />
        )}
      </div>
    </>
  );
}
