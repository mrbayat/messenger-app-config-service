import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '..', '..', '..');

const envCandidates = [
  path.resolve(__dirname, '..', '.env'),
  path.resolve(repoRoot, 'src', '.env'),
  path.resolve(repoRoot, '.env'),
];

for (const envPath of envCandidates) {
  if (!fs.existsSync(envPath)) continue;
  const lines = fs.readFileSync(envPath, 'utf8').split(/\r?\n/);
  for (const raw of lines) {
    const line = raw.trim();
    if (!line || line.startsWith('#')) continue;
    const eq = line.indexOf('=');
    if (eq === -1) continue;
    const key = line.slice(0, eq).trim();
    let val = line.slice(eq + 1).trim();
    if ((val.startsWith('"') && val.endsWith('"')) || (val.startsWith("'") && val.endsWith("'"))) {
      val = val.slice(1, -1);
    }
    if (!(key in process.env) || process.env[key] === '') {
      process.env[key] = val;
    }
  }
}

export const config = {
  grpcAddr: process.env.GRPC_ADDR || '127.0.0.1:9096',
  grpcTimeoutMs: Number(process.env.GRPC_TIMEOUT_MS || 10000),
  redisHost: process.env.REDIS_HOST || '127.0.0.1',
  redisPort: Number(process.env.REDIS_PORT || 6379),
  redisPassword: process.env.REDIS_PASSWORD || '',
  redisDb: Number(process.env.REDIS_DB || 0),
  postgresHost: process.env.POSTGRES_PRIMARY_HOST || '127.0.0.1',
  postgresPort: Number(process.env.POSTGRES_PRIMARY_PORT || 5432),
  postgresUser: process.env.POSTGRES_PRIMARY_USER || 'postgres',
  postgresPassword: process.env.POSTGRES_PRIMARY_PASSWORD || '',
  postgresDatabase: process.env.POSTGRES_DATABASE || 'messenger_app_config',
  clientConfigProtoPath: path.resolve(repoRoot, 'src', 'proto', 'clientconfig', 'v1', 'client_config.proto'),
  healthProtoPath: path.resolve(__dirname, 'health.proto'),
};
