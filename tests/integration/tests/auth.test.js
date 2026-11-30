import { describe, it, after } from 'node:test';
import assert from 'node:assert/strict';
import { getActiveClientConfig, closeGrpcClients, status } from '../src/grpc-client.js';

describe('Authentication (x-user-id)', () => {
  after(() => closeGrpcClients());

  it('rejects request without x-user-id metadata with UNAUTHENTICATED', async () => {
    await assert.rejects(
      () => getActiveClientConfig({ platform: 'android' }),
      (err) => err.code === status.UNAUTHENTICATED,
    );
  });

  it('rejects request with blank x-user-id with UNAUTHENTICATED', async () => {
    await assert.rejects(
      () => getActiveClientConfig({ userId: '   ', platform: 'android' }),
      (err) => err.code === status.UNAUTHENTICATED,
    );
  });

  it('accepts request with valid x-user-id', async () => {
    const resp = await getActiveClientConfig({
      userId: 'integration-test-user',
      platform: 'android',
    });
    assert.equal(resp.not_modified, false);
    assert.equal(resp.platform, 'android');
  });
});
