# Local social sign-in

`/sign-in` always shows Google and GitHub. The default mode leaves those buttons
disabled and keeps the two demo accounts available.

To enable social sign-in for the local test storefront:

1. Register a web OAuth client with each provider you want to enable. Use the
   exact origin in `BETTER_AUTH_URL` and append `/api/auth/callback/google` or
   `/api/auth/callback/github`. Open the storefront on that same origin.
2. Set `COMMERCE_AUTH_MODE=social` in both `apps/web/.env.local` and `apps/api/.env`.
   Keep `COMMERCE_DEMO=1` so the local commerce routes stay enabled.
3. Set the client ID and secret for each enabled provider in the storefront
   environment as listed in [the template](.env.example). Never commit credentials.
   Restart both applications after changing the environment.

Better Auth keeps social sessions in memory, separately from demo sessions.
Signing in again with the same provider account uses the same Go owner ID,
including after a restart. Accounts are not linked by email or shared across
providers. The Go API still owns the cart, orders, and all business decisions.
This is a local test mode, not a public deployment or a real payment flow.
