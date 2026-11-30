import { describe, it, after } from 'node:test';
import assert from 'node:assert/strict';
import { getActiveClientConfig, closeGrpcClients, status } from '../src/grpc-client.js';
import * as postgres from '../src/postgres.js';

const USER_ID = 'integration-user-config';

describe('ClientConfigService.GetActiveClientConfig', () => {
  after(async () => {
    closeGrpcClients();
    await postgres.close();
  });

  for (const platform of ['android', 'web']) {
    it(`returns active published config for ${platform} matching PostgreSQL`, async () => {
      const dbRow = await postgres.getActiveBundleRow(platform);
      assert.ok(dbRow, `expected active bundle in PostgreSQL for ${platform}`);

      const resp = await getActiveClientConfig({ userId: USER_ID, platform });
      assert.equal(resp.not_modified, false);
      assert.equal(resp.platform, platform);
      assert.equal(Number(resp.version), Number(dbRow.version));
      assert.equal(resp.etag, `"config-${dbRow.version}"`);
      assert.ok(resp.published_at, 'expected published_at timestamp');
      assert.ok(Buffer.isBuffer(resp.config_json) && resp.config_json.length > 0);

      const parsed = JSON.parse(resp.config_json.toString('utf8'));
      assert.equal(parsed.general.app_name, 'quantum');
      assert.equal(parsed.contacts.max_phone_numbers, 300);
      assert.equal(parsed.messaging.group.message_info_window_days, 7);
      assert.equal(parsed.media.file.retention_days, 60);
      assert.equal(parsed.socket.max_attempts, 0);
      assert.equal(parsed.features.group_polls, true);
      assert.equal(parsed.features.direct_message_edit, true);
    });
  }

  it('returns not_modified=true with empty config_json when if_none_match_version matches', async () => {
    const initial = await getActiveClientConfig({ userId: USER_ID, platform: 'android' });
    const version = Number(initial.version);

    const resp = await getActiveClientConfig({
      userId: USER_ID,
      platform: 'android',
      ifNoneMatchVersion: version,
    });
    assert.equal(resp.not_modified, true);
    assert.equal(Number(resp.version), version);
    assert.equal(resp.etag, initial.etag);
    assert.equal(resp.platform, 'android');
    assert.equal(resp.config_json.length, 0);
  });

  it('returns full config when if_none_match_version differs', async () => {
    const resp = await getActiveClientConfig({
      userId: USER_ID,
      platform: 'android',
      ifNoneMatchVersion: 999999,
    });
    assert.equal(resp.not_modified, false);
    assert.ok(resp.config_json.length > 0);
  });

  it('normalizes X-Client-Platform with spaces and uppercase', async () => {
    const resp = await getActiveClientConfig({ userId: USER_ID, platform: '  ANDROID  ' });
    assert.equal(resp.not_modified, false);
    assert.equal(resp.platform, 'android');
  });

  it('rejects missing X-Client-Platform header with INVALID_ARGUMENT', async () => {
    await assert.rejects(
      () => getActiveClientConfig({ userId: USER_ID }),
      (err) => err.code === status.INVALID_ARGUMENT,
    );
  });

  it('rejects invalid and "all" X-Client-Platform with INVALID_ARGUMENT', async () => {
    for (const bad of ['all', 'linux', '   ']) {
      await assert.rejects(
        () => getActiveClientConfig({ userId: USER_ID, platform: bad }),
        (err) => err.code === status.INVALID_ARGUMENT,
      );
    }
  });

  it('returns NOT_FOUND for platforms without an active version (ios, desktop)', async () => {
    for (const platform of ['ios', 'desktop']) {
      const dbRow = await postgres.getActiveBundleRow(platform);
      if (dbRow) continue;
      await assert.rejects(
        () => getActiveClientConfig({ userId: USER_ID, platform }),
        (err) => err.code === status.NOT_FOUND,
      );
    }
  });
});
