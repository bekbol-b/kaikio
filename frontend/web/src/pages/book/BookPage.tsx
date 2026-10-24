import { useEffect, useState } from "react";
import { useNavigate, useParams, useSearchParams } from "react-router";
import { useMutation, useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, ApiError } from "../../api";
import { Spinner, HeaderTools, canGoBack } from "../../components/ui";
import { Bird, Logo } from "../../components/Logo";
import MasterHome from "./MasterHome";
import ServiceView from "./ServiceView";
import TimeStep from "./TimeStep";
import ConfirmStep from "./ConfirmStep";

// The client's booking flow on kaikio.com/<slug>. Each step is in the URL
// (?service=3&step=time) so the phone's back button goes one step back.
export default function BookPage() {
  const { slug = "" } = useParams();
  const { t, i18n } = useTranslation();
  const [params, setParams] = useSearchParams();
  const master = useQuery({ queryKey: ["public-master", slug], queryFn: () => api.publicMaster(slug) });
  const [slot, setSlot] = useState<string | null>(null);
  // Shown on the time step when the chosen time was taken by someone else meanwhile.
  const [notice, setNotice] = useState<string | null>(null);
  const navigate = useNavigate();
  // ?move=<token>: the client is moving their booking, so picking a time saves it right away.
  const moveToken = params.get("move");
  const move = useMutation({
    mutationFn: (iso: string) => api.rescheduleClientBooking(moveToken ?? "", iso),
    onSuccess: () => navigate(`/b/${moveToken}`, { replace: true }),
    onError: (e) => {
      setSlot(null);
      setNotice(e.message);
    },
  });

  // First visit: show the page in the master's language unless the client picked one.
  useEffect(() => {
    let chosen = null;
    try {
      chosen = localStorage.getItem("kaikio_lang");
    } catch {
      // ignore
    }
    if (master.data && !chosen) i18n.changeLanguage(master.data.locale);
  }, [master.data, i18n]);

  const step = params.get("step");
  const where = params.toString();
  useEffect(() => {
    window.scrollTo(0, 0);
  }, [where]);

  if (master.isPending) return <Spinner />;
  if (master.error) {
    return (
      <div className="mx-auto flex min-h-dvh max-w-md flex-col px-5">
        <header className="flex items-center justify-between py-4">
          <Logo href="/" />
          <HeaderTools />
        </header>
        <div className="mt-16 flex flex-col items-start gap-6">
          <Bird size={96} mood="sleep" />
          <p className="display text-[32px]">
            {master.error instanceof ApiError && master.error.status === 404 ? t("master_not_found") : master.error.message}
          </p>
        </div>
      </div>
    );
  }

  const m = master.data;
  const service = m.services.find((s) => String(s.id) === params.get("service")) ?? null;
  const go = (next: Record<string, string>) => setParams(next);
  // A shared link can open mid-flow in a fresh tab, so step back by URL when there is no history.
  const up: Record<string, string> =
    step === "confirm" ? { service: String(service?.id), step: "time" } : step === "time" ? { service: String(service?.id) } : {};
  const back = () => (canGoBack() ? history.back() : setParams(up, { replace: true }));

  if (service && step === "confirm" && slot) {
    return (
      <ConfirmStep
        master={m}
        service={service}
        slot={slot}
        onBack={back}
        onTaken={(msg) => {
          setSlot(null);
          setNotice(msg);
          back();
        }}
      />
    );
  }
  if (service && (step === "time" || step === "confirm")) {
    return (
      <TimeStep
        master={m}
        service={service}
        selected={slot}
        notice={notice}
        onSelect={(iso) => {
          setSlot(iso);
          setNotice(null);
        }}
        onBack={moveToken ? () => navigate(`/b/${moveToken}`) : back}
        onNext={() => (moveToken ? slot && move.mutate(slot) : go({ service: String(service.id), step: "confirm" }))}
        nextLabel={moveToken ? t("move_here") : undefined}
        busy={move.isPending}
      />
    );
  }
  if (service) {
    return (
      <ServiceView master={m} service={service} onClose={back} onPick={() => go({ service: String(service.id), step: "time" })} />
    );
  }
  return (
    <MasterHome
      master={m}
      onOpen={(s) => go({ service: String(s.id) })}
      onPickTime={(s) => go({ service: String(s.id), step: "time" })}
    />
  );
}
