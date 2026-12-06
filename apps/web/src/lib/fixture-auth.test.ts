import assert from 'node:assert/strict';
import test from 'node:test';
import { testFixtureAuthEnabled } from './demo-auth-config.ts';

test('fixture identities require an explicit test flag and cannot replace customer auth', () => {
  const local = { COMMERCE_DEMO: '1' };
  assert.equal(testFixtureAuthEnabled(local), false);
  assert.equal(testFixtureAuthEnabled({ ...local, STOREFRONT_TEST_FIXTURES: '0' }), false);
  assert.equal(testFixtureAuthEnabled({ STOREFRONT_TEST_FIXTURES: '1' }), false);

  const fixtures = { ...local, STOREFRONT_TEST_FIXTURES: '1' };
  assert.equal(testFixtureAuthEnabled(fixtures), true);
  assert.equal(testFixtureAuthEnabled({ ...fixtures, COMMERCE_AUTH_MODE: '' }), true);
  assert.equal(testFixtureAuthEnabled({ ...fixtures, COMMERCE_AUTH_MODE: 'social' }), false);
});
