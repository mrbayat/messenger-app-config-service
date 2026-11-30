import Redis from 'ioredis';
import { config } from './config.js';

let sharedRedis = null;

function getClient() {
  if (!sharedRedis) {
    sharedRedis = new Redis({
      host: config.redisHost,
      port: config.redisPort,
      password: config.redisPassword || undefined,
      db: config.redisDb,
      maxRetriesPerRequest: 2,
      lazyConnect: false,
    });
  }
  return sharedRedis;
}

export function activeConfigKey(platform) {
  return `appcfg:active:${platform}`;
}

export async function get(key) {
  return getClient().get(key);
}

export async function getJSON(key) {
  const raw = await get(key);
  if (raw === null) return null;
  return JSON.parse(raw);
}

export async function set(key, value, ttlSeconds) {
  if (ttlSeconds && ttlSeconds > 0) {
    return getClient().set(key, value, 'EX', ttlSeconds);
  }
  return getClient().set(key, value);
}

export async function del(...keys) {
  if (keys.length === 0) return 0;
  return getClient().del(...keys);
}

export async function ttl(key) {
  return getClient().ttl(key);
}

export async function close() {
  if (sharedRedis) {
    await sharedRedis.quit();
    sharedRedis = null;
  }
}
