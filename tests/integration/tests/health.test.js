import { describe, it, after } from 'node:test';
import assert from 'node:assert/strict';
import { checkHealth, closeGrpcClients } from '../src/grpc-client.js';

describe('Health Check', () => {
  after(() => closeGrpcClients());

  it('returns SERVING for readiness without x-user-id', async () => {
    const resp = await checkHealth('');
    assert.equal(resp.status, 'SERVING');
  });

  it('returns SERVING for liveness without x-user-id', async () => {
    const resp = await checkHealth('liveness');
    assert.equal(resp.status, 'SERVING');
  });
});
