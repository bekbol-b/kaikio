// Where each half of Kaikio lives:
//   production  kaikio.com (clients)          app.kaikio.com (master cabinet)
//   staging     staging.kaikio.com            app-staging.kaikio.com
//   on the Mac  :3000 / :3001 (prod compose)  :3100 / :3101 (staging compose)
//   vite dev    :5173 serves both

const { protocol, hostname, port } = window.location;
const onKaikio = hostname === "kaikio.com" || hostname.endsWith(".kaikio.com");

export const isStaging = hostname.includes("staging") || port === "3100" || port === "3101";

export const isAppHost = /^app[.-]/.test(hostname) || ["3001", "3101", "5173"].includes(port);

function origin(app: boolean): string {
  if (onKaikio) {
    if (isStaging) return app ? "https://app-staging.kaikio.com" : "https://staging.kaikio.com";
    return app ? "https://app.kaikio.com" : "https://kaikio.com";
  }
  if (port === "5173") return `${protocol}//${hostname}:5173`;
  const base = isStaging ? 3100 : 3000;
  return `${protocol}//${hostname}:${base + (app ? 1 : 0)}`;
}

export const publicOrigin = () => origin(false);
export const appOrigin = () => origin(true);

/** The master's booking page, e.g. https://kaikio.com/aigerim */
export const publicURL = (slug: string) => `${publicOrigin()}/${slug}`;

/** The same URL without the scheme, for display: kaikio.com/aigerim */
export const shortURL = (url: string) => url.replace(/^https?:\/\//, "");
