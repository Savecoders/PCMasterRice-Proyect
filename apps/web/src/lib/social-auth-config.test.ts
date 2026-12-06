import assert from 'node:assert/strict';
import test from 'node:test';
import { publicSocialProviders, socialEmail, socialSubjectForEmail, socialSignInBody } from './social-auth-config.ts';
import { isAllowedOAuthCallback } from './demo-auth-config.ts';

const localEnv = {
  COMMERCE_DEMO: '1',
  BETTER_AUTH_URL: 'http://127.0.0.1:3000',
  BETTER_AUTH_SECRET: 'a0bcde123456789-ABCDEF-Uvwxyzzz##',
  COMMERCE_API_SECRET: 'b0bcde123456789-ABCDEF-Uvwxyzzz!!',
  GOOGLE_CLIENT_ID: 'fixture-google-id',
  GOOGLE_CLIENT_SECRET: 'fixture-google-credential',
  GITHUB_CLIENT_ID: 'fixture-github-id',
};

test('only configured providers are enabled, and never by default', () => {
  assert.deepEqual(publicSocialProviders(localEnv), []);
  assert.deepEqual(publicSocialProviders({ ...localEnv, COMMERCE_AUTH_MODE: 'social' }), ['google']);
  assert.deepEqual(publicSocialProviders({ ...localEnv, COMMERCE_AUTH_MODE: 'social', COMMERCE_DEMO: '0' }), []);
});

test('the same provider account has a stable pseudonymous owner, isolated from other identities', () => {
  const google = socialSubjectForEmail(socialEmail('google', '42'));
  assert.match(google ?? '', /^social-google-[0-9a-f]{64}$/);
  assert.equal(google, socialSubjectForEmail(socialEmail('google', '42')));
  assert.notEqual(google, socialSubjectForEmail(socialEmail('google', '43')));
  assert.notEqual(google, socialSubjectForEmail(socialEmail('github', 42)));
  assert.equal(socialSubjectForEmail('demo-shopper'), null);
  assert.throws(() => socialEmail('google', ''));
});

test('social initiation accepts only an enabled provider and approved application redirects', () => {
  assert.equal(socialSignInBody({ provider: 'google', callbackURL: '/cart', errorCallbackURL: '/sign-in?social=error' }, ['google']), true);
  assert.equal(socialSignInBody({ provider: 'github', callbackURL: '/cart' }, ['google']), false);
  assert.equal(socialSignInBody({ provider: 'google', callbackURL: '/orders', errorCallbackURL: '/register?next=%2Forders&social=error' }, ['google']), true);
  assert.equal(socialSignInBody({ provider: 'google', callbackURL: '/orders', errorCallbackURL: '/sign-in?social=error' }, ['google']), false);
  assert.equal(socialSignInBody({ provider: 'google', callbackURL: '//elsewhere.invalid' }, ['google']), false);
  assert.equal(socialSignInBody({ provider: 'google', idToken: {} }, ['google']), false);
});

test('an OAuth return preserves the local host check and only accepts GET', () => {
  const target = 'http://127.0.0.1:3000/api/auth/callback/google';
  const headers = { 'sec-fetch-site': 'cross-site' };
  assert.equal(isAllowedOAuthCallback(new Request(target, { headers }), localEnv.BETTER_AUTH_URL), true);
  assert.equal(isAllowedOAuthCallback(new Request(target, { headers, method: 'POST' }), localEnv.BETTER_AUTH_URL), false);
  assert.equal(isAllowedOAuthCallback(new Request(target, { headers: { ...headers, host: 'elsewhere.invalid' } }), localEnv.BETTER_AUTH_URL), false);
});
