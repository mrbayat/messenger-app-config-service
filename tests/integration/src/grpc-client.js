import grpc from '@grpc/grpc-js';
import protoLoader from '@grpc/proto-loader';
import { config } from './config.js';

const loaderOpts = {
  keepCase: true,
  longs: String,
  enums: String,
  defaults: true,
  oneofs: true,
};

let healthClient = null;
let clientConfigClient = null;

function getHealthClient() {
  if (!healthClient) {
    const pkgDef = protoLoader.loadSync(config.healthProtoPath, loaderOpts);
    const loaded = grpc.loadPackageDefinition(pkgDef);
    healthClient = new loaded.grpc.health.v1.Health(
      config.grpcAddr,
      grpc.credentials.createInsecure(),
    );
  }
  return healthClient;
}

function getClientConfigClient() {
  if (!clientConfigClient) {
    const pkgDef = protoLoader.loadSync(config.clientConfigProtoPath, loaderOpts);
    const loaded = grpc.loadPackageDefinition(pkgDef);
    clientConfigClient = new loaded.messenger.appconfig.v1.ClientConfigService(
      config.grpcAddr,
      grpc.credentials.createInsecure(),
    );
  }
  return clientConfigClient;
}

function deadline() {
  return new Date(Date.now() + config.grpcTimeoutMs);
}

export function checkHealth(service = '') {
  return new Promise((resolve, reject) => {
    getHealthClient().Check({ service }, { deadline: deadline() }, (err, resp) => {
      if (err) return reject(err);
      resolve(resp);
    });
  });
}

export function getActiveClientConfig({ userId, platform, ifNoneMatchVersion = 0 } = {}) {
  const md = new grpc.Metadata();
  if (userId !== undefined) {
    md.set('x-user-id', userId);
  }
  if (platform !== undefined) {
    md.set('x-client-platform', platform);
  }

  return new Promise((resolve, reject) => {
    getClientConfigClient().GetActiveClientConfig(
      { if_none_match_version: ifNoneMatchVersion },
      md,
      { deadline: deadline() },
      (err, resp) => {
        if (err) return reject(err);
        resolve(resp);
      },
    );
  });
}

export function closeGrpcClients() {
  if (healthClient) {
    healthClient.close();
    healthClient = null;
  }
  if (clientConfigClient) {
    clientConfigClient.close();
    clientConfigClient = null;
  }
}

export const status = grpc.status;
