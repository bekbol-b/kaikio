# Spike: Telegram Login (OIDC)

Throwaway probe for the accounts ADR. Lives only in branch `spike/telegram-login`,
is never merged into `main`, and is deleted after the spike.
No database, no accounts, nothing is saved: the page runs the login and shows
what Telegram returned (claims, phone format, nonce, cookie survival, User-Agent).

## 1. Test bot (BotFather)

1. `/newbot` → a separate test bot, e.g. `kaikio_login_test_bot`.
2. Bot Settings → Login Widget (Web Login) → Allowed URLs:
   `https://login-test.kaikio.com` (and `https://login-test.kaikio.com/callback` if it asks for redirect URIs).
3. Copy Client ID and Client Secret into `spikes/telegram-login/.env`
   (copy from `.env.example`). Never commit them or paste them in chat.

## 2. Address via Cloudflare Tunnel

Use the **staging** tunnel, not the prod one.
Cloudflare dashboard → Zero Trust → Networks → Tunnels → staging tunnel →
Public Hostname → Add: `login-test.kaikio.com` → `HTTP` →
`host.docker.internal:3200` (cloudflared runs in Docker on the Mac).

## 3. Run on the Mac

```sh
cd spikes/telegram-login
set -a; . ./.env; set +a
go run .
```

Open https://login-test.kaikio.com on each platform.

## 4. What to record per platform

iPhone Safari, Android Chrome, Telegram in-app browser (send the link to yourself
in Telegram and open it), desktop browser. For each: both buttons (with phone and
without), and once decline the phone request. Screenshot the result page.

## Cleanup

Stop the program, remove the `login-test` hostname from the tunnel, delete the
test bot (or revoke its secret), delete this branch.
