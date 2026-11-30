import pg from 'pg';
import { config } from './config.js';

const { Pool } = pg;

let sharedPool = null;

function getPool() {
  if (!sharedPool) {
    sharedPool = new Pool({
      host: config.postgresHost,
      port: config.postgresPort,
      user: config.postgresUser,
      password: config.postgresPassword,
      database: config.postgresDatabase,
      max: 5,
    });
  }
  return sharedPool;
}

export async function getActiveBundleRow(platform) {
  const res = await getPool().query(
    `SELECT b.id, b.version, b.platform, b.config, b.status, b.published_at
     FROM config_active_versions av
     INNER JOIN config_bundles b ON b.id = av.bundle_id
     WHERE av.platform = $1 AND b.status = 'published'`,
    [platform],
  );
  return res.rows[0] || null;
}

export async function close() {
  if (sharedPool) {
    await sharedPool.end();
    sharedPool = null;
  }
}
