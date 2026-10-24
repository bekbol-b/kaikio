import { useState, type FormEvent } from "react";
import { useNavigate, useSearchParams } from "react-router";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, setToken } from "../api";
import { Button, Card, ErrorText, Field, Input, LangSwitch } from "../components/ui";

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
    <div className="mx-auto flex min-h-screen max-w-sm flex-col justify-center gap-4 px-4">
      <div className="flex items-center justify-between">
        <span className="text-2xl font-bold">Kaikio</span>
        <LangSwitch />
      </div>
      <Card>
        <div className="mb-5 flex border-b border-slate-200 dark:border-slate-800">
          {(["login", "register"] as const).map((m) => (
            <button
              key={m}
              type="button"
              onClick={() => {
                setMode(m);
                submit.reset();
              }}
              className={`flex-1 cursor-pointer border-b-2 py-2.5 ${
                mode === m ? "border-indigo-600 font-semibold text-indigo-600" : "border-transparent text-slate-500"
              }`}
            >
              {t(m)}
            </button>
          ))}
        </div>
        <form onSubmit={onSubmit} className="flex flex-col gap-4">
          <Field label={t("email")}>
            <Input type="email" autoComplete="email" required value={email} onChange={(e) => setEmail(e.target.value)} />
          </Field>
          <Field label={t("password")}>
            <Input
              type="password"
              minLength={8}
              required
              autoComplete={mode === "login" ? "current-password" : "new-password"}
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
          </Field>
          <Button type="submit" disabled={submit.isPending}>
            {t(mode)}
          </Button>
          <ErrorText error={submit.error} />
        </form>
      </Card>
    </div>
  );
}
