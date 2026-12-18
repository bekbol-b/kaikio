import { useEffect, useState } from "react";
import { Link, useNavigate, useParams, useSearchParams } from "react-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, ApiError } from "../../api";
import { chosenLang } from "../../i18n";
import { Spinner, HeaderTools, buttonCls, canGoBack } from "../../components/ui";
import { Bird, Logo } from "../../components/Logo";
import MasterHome from "./MasterHome";
import ServiceView from "./ServiceView";
import TimeStep from "./TimeStep";
import { localize } from "../../translations";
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
  const qc = useQueryClient();
  // ?move=<token>: the client is moving their booking, so picking a time saves it right away.
  const moveToken = params.get("move");
  const move = useMutation({
    mutationFn: (iso: string) => api.rescheduleClientBooking(moveToken ?? "", iso),
    onSuccess: (b) => {
      // The booking page shows the new time at once, not the old copy until a refetch.
      qc.setQueryData(["client-booking", b.cancel_token], b);
      qc.invalidateQueries({ queryKey: ["slots", slug] });
      navigate(`/b/${b.cancel_token}`, { replace: true });
    },
    onError: (e) => {
      setSlot(null);
      setNotice(e.message);
    },
  });

  // Show the page in the master's language unless the client picked one with the switch.
  useEffect(() => {
    if (master.data && !chosenLang()) i18n.changeLanguage(master.data.locale);
  }, [master.data, i18n]);

  const step = params.get("step");
  const serviceParam = params.get("service");
  const where = params.toString();
  // A time picked for one service doesn't carry over to another.
  useEffect(() => {
    setSlot(null);
    setNotice(null);
  }, [serviceParam]);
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

  const m = localize(master.data, i18n.language);
  const service = m.services.find((s) => String(s.id) === serviceParam) ?? null;
  // Every step keeps ?move, or the client would make a second booking instead of moving.
  const keep: Record<string, string> = moveToken ? { move: moveToken } : {};
  const go = (next: Record<string, string>) => setParams({ ...next, ...keep });

  if (moveToken && !service) {
    // The master hid this service: it can't be booked online, so it can't be moved here either.
    return (
      <div className="mx-auto flex min-h-dvh max-w-md flex-col px-5">
        <header className="flex items-center justify-between py-4">
          <Logo href="/" />
          <HeaderTools />
        </header>
        <div className="mt-16 flex flex-col items-start gap-6">
          <Bird size={96} mood="sleep" />
          <div className="flex flex-col gap-3">
            <h1 className="display text-[32px]">{t("move_service_gone_title")}</h1>
            <p className="text-base text-body">{t("move_service_gone")}</p>
          </div>
          <Link to={`/b/${moveToken}`} className={buttonCls("primary", "lg", "self-stretch")}>
            {t("to_my_booking")}
          </Link>
        </div>
      </div>
    );
  }
  // A shared link can open mid-flow in a fresh tab, so step back by URL when there is no history.
  const up: Record<string, string> =
    step === "confirm" ? { service: String(service?.id), step: "time" } : step === "time" ? { service: String(service?.id) } : {};
  const back = () => (canGoBack() ? history.back() : setParams({ ...up, ...keep }, { replace: true }));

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
  // Moving keeps the booking's service, so the move flow is only the time step.
  if (service && (step === "time" || step === "confirm" || moveToken)) {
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
