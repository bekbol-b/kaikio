import { useState, type FormEvent } from "react";
import { Link, useNavigate, useSearchParams } from "react-router";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, setToken } from "../api";
import { Button, ErrorText, Field, Input, cx, HeaderTools } from "../components/ui";
import { Logo } from "../components/Logo";
import { publicOrigin } from "../hosts";

export default function LoginPage() {
  const { t, i18n } = useTranslation();
  const [params] = useSearchParams();
  const [mode, setMode] = useState<"login" | "register">(params.get("mode") === "register" ? "register" : "login");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const navigate = useNavigate();
  const qc = useQueryClient();

  const submit = useMutation({
    mutationFn: () => (mode === "login" ? api.login(email, password) : api.register(email, password, i18n.language)),
    onSuccess: ({ token }) => {
      setToken(token);
      qc.clear();
      navigate("/", { replace: true });
    },
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    submit.mutate();
  }

  return (
    <div className="mx-auto flex min-h-dvh max-w-md flex-col px-5 pb-10">
      <header className="flex items-center justify-between py-4">
        <Logo href={`${publicOrigin()}/pro`} pro />
        <HeaderTools />
      </header>

      <h1 className="display pt-10 text-[38px]">{mode === "login" ? t("login_title") : t("register_title")}</h1>
      <p className="pt-2 text-[15px] text-muted">{mode === "login" ? t("login_sub") : t("register_sub")}</p>

      <div className="mt-6 grid grid-cols-2 rounded-[14px] bg-chip p-1">
        {(["login", "register"] as const).map((m) => (
          <button
            key={m}
            type="button"
            onClick={() => {
              setMode(m);
              submit.reset();
            }}
            className={cx("h-[38px] cursor-pointer rounded-[10px] text-sm transition", mode === m ? "bg-paper" : "text-muted")}
          >
            {t(m)}
          </button>
        ))}
      </div>

      <form onSubmit={onSubmit} className="flex flex-col gap-4 pt-6">
        <Field label={t("email")}>
          <Input type="email" autoComplete="email" required value={email} onChange={(e) => setEmail(e.target.value)} />
        </Field>
        <Field label={t("password")} hint={mode === "register" ? t("password_hint") : undefined}>
          <Input
            type="password"
            minLength={8}
            required
            autoComplete={mode === "login" ? "current-password" : "new-password"}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
        </Field>
        <ErrorText error={submit.error} />
        <Button type="submit" size="lg" disabled={submit.isPending}>
          {mode === "login" ? t("login") : t("create_account")}
        </Button>
        {mode === "login" && (
          <Link
            to={email ? `/forgot?email=${encodeURIComponent(email)}` : "/forgot"}
            className="self-center py-2 text-sm text-muted hover:text-ink"
          >
            {t("forgot_password")}
          </Link>
        )}
      </form>
    </div>
  );
}
