import { useEffect, useRef, useState, type FormEvent, type ReactNode } from "react";
import { Link, useNavigate, useSearchParams } from "react-router";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, ApiError, setToken } from "../api";
import { Button, buttonCls, ErrorText, Field, HeaderTools, Input } from "../components/ui";
import { Logo } from "../components/Logo";
import { publicOrigin } from "../hosts";

/** The same frame as the sign-in page. */
function AuthShell({ title, sub, children }: { title: string; sub: string; children: ReactNode }) {
  return (
    <div className="mx-auto flex min-h-dvh max-w-md flex-col px-5 pb-10">
      <header className="flex items-center justify-between py-4">
        <Logo href={`${publicOrigin()}/pro`} pro />
        <HeaderTools />
      </header>
      <h1 className="display pt-10 text-[34px]">{title}</h1>
      {sub && <p className="pt-2 text-[15px] text-muted">{sub}</p>}
      {children}
    </div>
  );
}

function BackToLogin() {
  const { t } = useTranslation();
  return (
    <Link to="/login" className="self-center py-2 text-sm text-muted hover:text-ink">
      {t("back_to_login")}
    </Link>
  );
}

/** "Forgot password?": asks for the email and sends a reset link. */
export function ForgotPage() {
  const { t } = useTranslation();
  const [params] = useSearchParams();
  const [email, setEmail] = useState(params.get("email") ?? "");
  const send = useMutation({ mutationFn: () => api.forgotPassword(email.trim()) });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    send.mutate();
  }

  return (
    <AuthShell title={t("forgot_title")} sub={t("forgot_sub")}>
      {send.isSuccess ? (
        <div className="flex flex-col gap-4 pt-6">
          <p className="rounded-[14px] bg-surface p-4 text-[15px]">{t("forgot_sent", { email: email.trim() })}</p>
          <BackToLogin />
        </div>
      ) : (
        <form onSubmit={onSubmit} className="flex flex-col gap-4 pt-6">
          <Field label={t("email")}>
            <Input type="email" autoComplete="email" required value={email} onChange={(e) => setEmail(e.target.value)} />
          </Field>
          <ErrorText error={send.error} />
          <Button type="submit" size="lg" disabled={send.isPending}>
            {t("send_link")}
          </Button>
          <BackToLogin />
        </form>
      )}
    </AuthShell>
  );
}

/** Opened from the reset email: sets a new password and signs in. */
export function ResetPage() {
  const { t } = useTranslation();
  const [params] = useSearchParams();
  // Read once, then drop it from the address bar so it doesn't stay in
  // history or end up in a screenshot.
  const [token] = useState(() => params.get("token") ?? "");
  useEffect(() => {
    if (params.has("token")) history.replaceState(history.state, "", "/reset");
  }, [params]);
  const [password, setPassword] = useState("");
  const navigate = useNavigate();
  const qc = useQueryClient();

  const save = useMutation({
    mutationFn: () => api.resetPassword(token, password),
    onSuccess: ({ token }) => {
      setToken(token);
      qc.clear();
      navigate("/", { replace: true });
    },
  });
  const linkDead = !token || (save.error instanceof ApiError && save.error.code === "reset_link_invalid");

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    save.mutate();
  }

  return (
    <AuthShell title={t("reset_title")} sub={t("reset_sub")}>
      <form onSubmit={onSubmit} className="flex flex-col gap-4 pt-6">
        <Field label={t("new_password")} hint={t("password_hint")}>
          <Input
            type="password"
            autoComplete="new-password"
            minLength={8}
            required
            autoFocus
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
        </Field>
        <ErrorText error={save.error ?? (token ? null : new Error(t("reset_link_missing")))} />
        {linkDead ? (
          <Link to="/forgot" className="self-center py-2 text-sm text-ink underline underline-offset-4">
            {t("request_new_link")}
          </Link>
        ) : (
          <Button type="submit" size="lg" disabled={save.isPending}>
            {t("set_password")}
          </Button>
        )}
      </form>
    </AuthShell>
  );
}

/** Opened from the email sent to a new address: completes the change and
 *  signs in on this device. */
export function ConfirmEmailPage() {
  const { t } = useTranslation();
  const [params] = useSearchParams();
  const [token] = useState(() => params.get("token") ?? "");
  const qc = useQueryClient();
  const confirm = useMutation({
    mutationFn: () => api.confirmEmail(token),
    onSuccess: ({ token, user }) => {
      setToken(token);
      qc.clear();
      qc.setQueryData(["me"], user);
    },
  });
  // The link works once, so send it once even when React runs effects twice.
  const sent = useRef(false);
  const { mutate } = confirm;
  useEffect(() => {
    if (params.has("token")) history.replaceState(history.state, "", "/confirm-email");
    if (token && !sent.current) {
      sent.current = true;
      mutate();
    }
  }, [params, token, mutate]);

  return (
    <AuthShell title={t("confirm_email_title")} sub="">
      <div className="flex flex-col gap-4 pt-6">
        {confirm.isSuccess ? (
          <>
            <p className="rounded-[14px] bg-surface p-4 text-[15px]">
              {t("email_confirmed", { email: confirm.data.user.email })}
            </p>
            <Link to="/" className={buttonCls("primary", "lg")}>
              {t("to_cabinet")}
            </Link>
          </>
        ) : confirm.isError || !token ? (
          <>
            <ErrorText error={confirm.error ?? new Error(t("reset_link_missing"))} />
            <Link to="/account" className="self-center py-2 text-sm text-ink underline underline-offset-4">
              {t("change_email_again")}
            </Link>
          </>
        ) : (
          <p className="text-[15px] text-muted">{t("loading")}</p>
        )}
      </div>
    </AuthShell>
  );
}
