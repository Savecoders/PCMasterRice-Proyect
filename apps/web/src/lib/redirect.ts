const STRIPE_CHECKOUT_ORIGIN = 'https://checkout.stripe.com';

export function isAllowedCheckoutRedirect(checkoutUrl: string, appOrigin: string): boolean {
  try {
    const parsed = new URL(checkoutUrl);
    const allowedApp = new URL(appOrigin);
    if (parsed.protocol === 'https:' && parsed.origin === STRIPE_CHECKOUT_ORIGIN) {
      return true;
    }
    if (
      (parsed.protocol === 'https:' || parsed.protocol === 'http:') &&
      parsed.origin === allowedApp.origin
    ) {
      return true;
    }
    return false;
  } catch {
    return false;
  }
}
