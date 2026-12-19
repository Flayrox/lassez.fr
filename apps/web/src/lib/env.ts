import path from 'node:path';
import dotenv from 'dotenv';

let loaded = false;

function ensureLoaded() {
  if (loaded) return;
  loaded = true;
  // Essaie le .env racine (apps/web -> ../..) puis le .env local
  const candidates = [
    path.resolve(process.cwd(), '.env'),
    path.resolve(process.cwd(), '../../.env'),
  ];
  for (const candidate of candidates) {
    dotenv.config({ path: candidate, override: false });
  }
}

export function getEnv(key: string, fallback = ''): string {
  ensureLoaded();
  const procVal = process.env[key];
  if (procVal !== undefined && procVal !== '') return procVal;
  const metaEnv = (import.meta as unknown as { env?: Record<string, string | undefined> }).env;
  const val = metaEnv?.[key];
  if (val !== undefined && val !== '') return val;
  return fallback;
}
