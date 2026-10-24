import { Link } from "react-router";
import { cx } from "./ui";

export type BirdMood = "calm" | "call" | "sleep";

/** The Kaikio cuckoo. Body is a clock face, the yellow wing is a booked slot.
 *  calm is the logo, call (open beak) is for reminders and "you're booked",
 *  sleep is for days off. Colors follow the theme tokens. */
export function Bird({
  size = 28,
  mood = "calm",
  className,
  label,
}: {
  size?: number;
  mood?: BirdMood;
  className?: string;
  label?: string;
}) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="10 0 112 112"
      className={cx("shrink-0", className)}
      {...(label ? { role: "img", "aria-label": label } : { "aria-hidden": true })}
    >
      <path d="M50 27 Q49 11 64 7 Q61 19 60 26 Z" className="fill-ink" />
      <circle cx="56" cy="64" r="40" className="fill-ink" />
      {mood === "call" ? (
        <g className="fill-accent stroke-accent" strokeWidth="2.5" strokeLinejoin="round">
          <path d="M89 44 L115 41 L91 54 Z" />
          <path d="M91 59 L108 65 L89 67 Z" />
        </g>
      ) : (
        <path d="M91 46 L114 54 L91 62 Z" className="fill-accent stroke-accent" strokeWidth="2.5" strokeLinejoin="round" />
      )}
      {mood === "sleep" ? (
        <path d="M68 49 Q75 55 82 49" fill="none" className="stroke-paper" strokeWidth="3.5" strokeLinecap="round" />
      ) : (
        <>
          <circle cx="75" cy="47" r="8.5" className="fill-paper" />
          <circle cx="77.8" cy="46.5" r="4.3" className="fill-ink" />
        </>
      )}
      <path d="M56 64 L49.01 90.08 A27 27 0 0 1 29.92 57.01 Z" className="fill-accent" />
    </svg>
  );
}

/** Bird + "kaikio" wordmark, optionally with the "pro" badge. */
export function Logo({ href, to, pro, size = 26 }: { href?: string; to?: string; pro?: boolean; size?: number }) {
  const inner = (
    <>
      <Bird size={size} />
      <span className="text-[21px] leading-none font-medium tracking-[-0.045em]">kaikio</span>
      {pro && <span className="ml-0.5 rounded-md bg-accent px-1.5 py-0.5 text-[13px] leading-none">pro</span>}
    </>
  );
  const cls = "flex items-center gap-1.5";
  if (to)
    return (
      <Link to={to} className={cls} aria-label="Kaikio">
        {inner}
      </Link>
    );
  if (href)
    return (
      <a href={href} className={cls} aria-label="Kaikio">
        {inner}
      </a>
    );
  return <span className={cls}>{inner}</span>;
}
