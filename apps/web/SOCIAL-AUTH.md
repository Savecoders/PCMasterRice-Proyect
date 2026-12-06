# Local social sign-in

`/sign-in` and `/register` only show providers that are ready to use. In the default
mode, sign-in offers a choice between the two test profiles and registration
explains why customer accounts are unavailable. Email/password enrollment
remains disabled. A first-time social sign-in creates the local Better Auth
profile through the provider; later sign-ins use the same commerce identity.

To enable social sign-in for the local test storefront:

1. Register a web OAuth client with each provider you want to enable. Use the
   exact origin in `BETTER_AUTH_URL` and append `/api/auth/callback/google` or
   `/api/auth/callback/github`. Open the storefront on that same origin.
2. Set `COMMERCE_AUTH_MODE=social` in both `apps/web/.env.local` and `apps/api/.env`.
   Keep `COMMERCE_DEMO=1` so the local commerce routes stay enabled.
3. Set the client ID and secret for each enabled provider in the storefront
   environment as listed in [the template](.env.example). Never commit credentials.
   Restart both applications after changing the environment.

Use the exact configured origin when testing auth. When the browser opens
`/sign-in` or `/register` through another local hostname on the same port, the
storefront sends it to the configured origin before showing the form.

Better Auth keeps social sessions in memory, separately from demo sessions.
Signing in again with the same provider account uses the same Go owner ID,
including after a restart. Accounts are not linked by email or shared across
providers. The Go API still owns the cart, orders, and all business decisions.
This is a local test mode, not a public deployment or a real payment flow.
