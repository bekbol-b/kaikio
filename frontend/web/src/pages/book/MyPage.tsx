import { useEffect, useRef, useState } from "react";
import { Link } from "react-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, ApiError, getClientToken, setClientToken, type MyBooking } from "../../api";
import { Badge, Button, ErrorText, HeaderTools, Spinner, buttonCls } from "../../components/ui";
import { Bird, Logo } from "../../components/Logo";
import { publicOrigin } from "../../hosts";
import { fmtMoney, fmtPhone, fmtTime, fmtWeekdayDate } from "../../time";

// kaikio.com/my: the client's bookings with every master, after signing in
// with the Telegram bot (it asks to share their phone number).
export default function MyPage() {
  const { t } = useTranslation();
  const [signedIn, setSignedIn] = useState(() => getClientToken() !== null);

  return (
    <div className="mx-auto flex min-h-dvh max-w-md flex-col pb-10">
      <header className="flex items-center justify-between px-5 py-4">
        <Logo href={publicOrigin()} />
        <HeaderTools />
      </header>
      <h1 className="display px-5 pt-6 text-[38px]">{t("my_title")}</h1>
      {signedIn ? <Bookings onSignOut={() => setSignedIn(false)} /> : <SignIn onDone={() => setSignedIn(true)} />}
    </div>
  );
}

const POLL_MS = 2000;

/** "Sign in with Telegram": the bot asks for the number, this page waits for it. */
function SignIn({ onDone }: { onDone: () => void }) {
  const { t } = useTranslation();
  const qc = useQueryClient();
  // The link is made ahead, so the tap opens Telegram straight away.
  const login = useMutation({ mutationFn: api.startClientLogin });
  const [waiting, setWaiting] = useState(false);
  const start = useRef(login.mutate);
  start.current = login.mutate;
  useEffect(() => start.current(), []);

  const data = login.data;
  useEffect(() => {
    if (!waiting || !data) return;
    let stopped = false;
    const tick = async () => {
      if (stopped) return;
      try {
        const res = await api.checkClientLogin(data.code, data.secret);
        if (res.token) {
          setClientToken(res.token);
          qc.removeQueries({ queryKey: ["my"] });
          onDone();
          return;
        }
      } catch (e) {
        // The sign-in expired: start a new one, the next tap opens a fresh link.
        if (e instanceof ApiError && e.status === 410) {
          setWaiting(false);
          start.current();
          return;
        }
      }
      if (!stopped) timer = setTimeout(tick, POLL_MS);
    };
    let timer = setTimeout(tick, POLL_MS);
    return () => {
      stopped = true;
      clearTimeout(timer);
    };
  }, [waiting, data, onDone, qc]);

  const unavailable = login.error instanceof ApiError && login.error.status === 503;
  return (
    <section className="flex flex-col gap-5 px-5 pt-4">
      <Bird size={72} mood="call" />
      <p className="text-base leading-relaxed text-body">{unavailable ? t("my_login_unavailable") : t("my_login_text")}</p>
      {!unavailable && (
        <a
          className={buttonCls("primary", "lg", data ? undefined : "pointer-events-none opacity-50")}
          href={data?.url}
          target="_blank"
          rel="noopener"
          aria-disabled={!data}
          onClick={() => setWaiting(true)}
        >
          {t("my_login_button")}
        </a>
      )}
      {waiting && (
        <p className="flex items-center gap-2 text-[15px] text-muted" role="status">
          <span aria-hidden="true" className="h-2 w-2 animate-pulse rounded-full bg-accent" />
          {t("my_login_waiting")}
        </p>
      )}
      {!unavailable && <ErrorText error={login.error} />}
    </section>
  );
}

function Bookings({ onSignOut }: { onSignOut: () => void }) {
  const { t } = useTranslation();
  const me = useQuery({ queryKey: ["my", "me"], queryFn: api.clientMe, retry: false });
  const list = useQuery({ queryKey: ["my", "bookings"], queryFn: api.clientBookings, retry: false });
  const logout = useMutation({
    mutationFn: api.clientLogout,
    onSettled: () => {
      setClientToken(null);
      onSignOut();
    },
  });

  // The session ended on the server (expired or signed out elsewhere).
  const gone = [me.error, list.error].some((e) => e instanceof ApiError && e.status === 401);
  useEffect(() => {
    if (gone) onSignOut();
  }, [gone, onSignOut]);

  // Remember the name and number, so the booking form is already filled in.
  useEffect(() => {
    if (!me.data) return;
    try {
      const saved = JSON.parse(localStorage.getItem("kaikio_client") ?? "{}");
      localStorage.setItem("kaikio_client", JSON.stringify({ name: saved.name || me.data.name, phone: me.data.phone }));
    } catch {
      // ignore
    }
  }, [me.data]);

  if (list.isPending) return <Spinner />;
  const now = Date.now();
  const all = list.data ?? [];
  const upcoming = all
    .filter((b) => b.status === "confirmed" && new Date(b.ends_at).getTime() > now)
    .sort((a, b) => a.starts_at.localeCompare(b.starts_at));
  const past = all.filter((b) => !upcoming.includes(b));

  return (
    <>
      <ErrorText error={list.error} />
      {all.length === 0 && (
        <p className="px-5 pt-4 text-base text-body">{t("my_empty", { phone: fmtPhone(me.data?.phone ?? "") })}</p>
      )}
      {upcoming.length > 0 && (
        <section className="flex flex-col gap-2 px-5 pt-6">
          <h2 className="mb-1 text-[13px] text-muted">{t("my_upcoming")}</h2>
          {upcoming.map((b) => (
            <Card key={b.cancel_token} b={b} />
          ))}
        </section>
      )}
      {past.length > 0 && (
        <section className="flex flex-col gap-2 px-5 pt-8">
          <h2 className="mb-1 text-[13px] text-muted">{t("my_past")}</h2>
          {past.map((b) => (
            <Card key={b.cancel_token} b={b} past />
          ))}
        </section>
      )}
      <div className="mt-auto flex flex-col items-center gap-1 px-5 pt-12">
        {me.data && <span className="text-[13px] text-muted">{fmtPhone(me.data.phone)}</span>}
        <Button variant="ghost" disabled={logout.isPending} onClick={() => logout.mutate()}>
          {t("logout")}
        </Button>
      </div>
    </>
  );
}

function Card({ b, past }: { b: MyBooking; past?: boolean }) {
  const { t } = useTranslation();
  const tz = b.timezone;
  return (
    <div className="flex flex-col rounded-[14px] bg-surface">
      <Link to={`/b/${b.cancel_token}`} className="flex flex-col gap-1 px-4 pt-3.5 pb-3">
        <span className="flex items-center justify-between gap-3">
          <span className="text-[15px] first-letter:uppercase">
            {fmtWeekdayDate(b.starts_at, tz)}, {fmtTime(b.starts_at, tz)}
          </span>
          {b.status !== "confirmed" && (
            <Badge tone={b.status === "completed" ? "ok" : "plain"}>{t(`my_status.${b.status}`)}</Badge>
          )}
        </span>
        <span className="text-[13px] text-muted">
          {b.service_name} · {b.master_name} · {fmtMoney(b.price)}
        </span>
      </Link>
      {past && b.service_id !== null && (
        <Link
          to={`/${b.master_slug}?service=${b.service_id}&step=time`}
          className="border-t border-line px-4 py-3 text-[15px] hover:bg-chip"
        >
          {t("book_again")}
        </Link>
      )}
    </div>
  );
}
