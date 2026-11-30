import { describe, it, after } from 'node:test';
import assert from 'node:assert/strict';
import { getActiveClientConfig, closeGrpcClients } from '../src/grpc-client.js';
import * as redis from '../src/redis.js';

const USER_ID = 'integration-user-cache';

describe('Redis Cache-Aside & Resilience', () => {
  after(async () => {
    closeGrpcClients();
    await redis.close();
  });

  it('populates appcfg:active:android on cache miss with ~24h TTL', async () => {
    const key = redis.activeConfigKey('android');
    await redis.del(key);

    const before = await redis.get(key);
    assert.equal(before, null);

    const resp = await getActiveClientConfig({ userId: USER_ID, platform: 'android' });
    assert.equal(resp.not_modified, false);

    const cached = await redis.getJSON(key);
    assert.ok(cached, 'expected Redis key to be populated after miss');
    assert.equal(Number(cached.Version), Number(resp.version));

    const remainingTTL = await redis.ttl(key);
    assert.ok(remainingTTL > 23 * 3600 && remainingTTL <= 24 * 3600, `unexpected TTL: ${remainingTTL}s`);
  });

  it('falls back to PostgreSQL and heals cache when Redis contains corrupted JSON', async () => {
    const key = redis.activeConfigKey('web');
    await redis.set(key, '{not-valid-json', 60);

    const resp = await getActiveClientConfig({ userId: USER_ID, platform: 'web' });
    assert.equal(resp.not_modified, false);
    assert.equal(resp.platform, 'web');

    const healed = await redis.getJSON(key);
    assert.ok(healed, 'expected corrupted cache entry to be healed');
    assert.equal(Number(healed.Version), Number(resp.version));
  });

  it('handles concurrent GetActiveClientConfig requests cleanly', async () => {
    const key = redis.activeConfigKey('android');
    await redis.del(key);

    const results = await Promise.all(
      Array.from({ length: 10 }, () => getActiveClientConfig({ userId: USER_ID, platform: 'android' })),
    );

    const firstVersion = results[0].version;
    for (const r of results) {
      assert.equal(r.not_modified, false);
      assert.equal(r.version, firstVersion);
      assert.equal(r.platform, 'android');
    }
  });
});
