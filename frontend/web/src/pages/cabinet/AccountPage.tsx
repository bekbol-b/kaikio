import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, setToken, type User } from "../../api";
import { Button, ErrorText, Field, IconButton, Input, Spinner } from "../../components/ui";

/** Email and password of the master's account. */
export default function AccountPage() {
  const { t } = useTranslation();
  const me = useQuery({ queryKey: ["me"], queryFn: api.me });
  return (
    <div className="flex flex-col pb-6">
      <div className="px-5 pt-4 lg:hidden">
        <IconButton icon="back" label={t("back")} to="/profile" />
      </div>
      <h1 className="display px-5 pt-5 text-[32px] lg:pt-7 lg:text-[40px]">{t("account_security")}</h1>
      <p className="px-5 pt-2 text-[15px] text-muted">{t("account_hint")}</p>
      {me.isPending && <Spinner />}
      <div className="px-5">
        <ErrorText error={me.error} />
      </div>
      {me.data && (
        <>
          <EmailForm user={me.data} />
          <PasswordForm />
        </>
      )}
    </div>
  );
}

/** Keeps this device signed in with the token the change returned. */
function useSignedIn() {
  const qc = useQueryClient();
  return ({ token, user }: { token: string; user: User }) => {
    setToken(token);
    qc.setQueryData(["me"], user);
  };
}

function EmailForm({ user }: { user: User }) {
  const { t } = useTranslation();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [sentTo, setSentTo] = useState("");

  const save = useMutation({
    mutationFn: () => api.changeEmail(email.trim(), password),
    onSuccess: (res) => setSentTo(res.pending_email),
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    save.mutate();
  }

  return (
    <section className="px-5 pt-8">
      <h2 className="text-[22px] font-light tracking-tight">{t("change_email")}</h2>
      <p className="pt-1 pb-4 text-[15px] text-muted">{user.email}</p>
      {sentTo ? (
        <p className="rounded-[14px] bg-surface p-4 text-[15px]">{t("email_link_sent", { email: sentTo })}</p>
      ) : (
        <form onSubmit={onSubmit} className="flex flex-col gap-4">
          <Field label={t("new_email")}>
            <Input type="email" autoComplete="email" required value={email} onChange={(e) => setEmail(e.target.value)} />
          </Field>
          <Field label={t("current_password")}>
            <Input
              type="password"
              autoComplete="current-password"
              required
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
          </Field>
          <ErrorText error={save.error} />
          <Button type="submit" size="lg" variant="secondary" disabled={save.isPending}>
            {t("change_email")}
          </Button>
        </form>
      )}
    </section>
  );
}

function PasswordForm() {
  const { t } = useTranslation();
  const signedIn = useSignedIn();
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [done, setDone] = useState(false);

  const save = useMutation({
    mutationFn: () => api.changePassword(current, next),
    onSuccess: (res) => {
      signedIn(res);
      setDone(true);
    },
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    save.mutate();
  }

  return (
    <section className="px-5 pt-8">
      <h2 className="pb-4 text-[22px] font-light tracking-tight">{t("change_password")}</h2>
      {done ? (
        <p className="rounded-[14px] bg-surface p-4 text-[15px]">{t("password_changed")}</p>
      ) : (
        <form onSubmit={onSubmit} className="flex flex-col gap-4">
          <Field label={t("current_password")}>
            <Input
              type="password"
              autoComplete="current-password"
              required
              value={current}
              onChange={(e) => setCurrent(e.target.value)}
            />
          </Field>
          <Field label={t("new_password")} hint={t("password_hint")}>
            <Input
              type="password"
              autoComplete="new-password"
              minLength={8}
              required
              value={next}
              onChange={(e) => setNext(e.target.value)}
            />
          </Field>
          <ErrorText error={save.error} />
          <Button type="submit" size="lg" variant="secondary" disabled={save.isPending}>
            {t("change_password")}
          </Button>
        </form>
      )}
    </section>
  );
}
