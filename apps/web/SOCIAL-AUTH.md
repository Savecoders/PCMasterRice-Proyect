# Local customer sign-in

`/sign-in` and `/register` support email and password after you start the store
with `make dev` (or separately with `pnpm dev` for the web app). No OAuth
credentials are needed for this flow. Registration requires a name, an email,
and at least 12 password characters. Better Auth hashes passwords and stores
accounts and sessions in `apps/web/.local/customer-auth/store.sqlite`. Keep
that private directory and the local auth secret to preserve accounts across
restarts. Next.js accesses Better Auth over the launcher's private local
socket, not through a database connection.

Google, LinkedIn, and Facebook are optional. To enable any method locally:

1. Register a web OAuth client with each provider you want to enable. Use the
   exact origin in `BETTER_AUTH_URL` and append `/api/auth/callback/google`,
   `/api/auth/callback/linkedin`, or `/api/auth/callback/facebook`. Open the
   storefront on that same origin.
2. Set `COMMERCE_AUTH_MODE=social` in both `apps/web/.env.local` and `apps/api/.env`.
   Keep `COMMERCE_DEMO=1` so the local commerce routes stay enabled.
3. Set the client ID and secret for each enabled provider in the storefront
   environment as listed in [the template](.env.example). Never commit credentials.
   Restart both applications after changing the environment.

Use the exact configured origin when testing auth. When the browser opens
`/sign-in` or `/register` through another local hostname on the same port, the
storefront sends it to the configured origin before showing the form.

Signing in again with the same credentials or provider account uses the same
Go owner ID. Methods are not linked by email: use the original method to
find the same cart and orders. The Go API still owns all commerce data and
decisions. This loopback-only setup does not send verification or password
reset mail and is not a public deployment or a real payment flow.
The disposable `make test-e2e` runner alone opts into fixture credentials;
they are never available as choices in the storefront UI.
