import argon2 from 'argon2';

export async function hashSecretKey(rawKey: string): Promise<string> {
  return await argon2.hash(rawKey, {
    type: argon2.argon2id,
    memoryCost: 65536, // 64 MB
    timeCost: 3,
    parallelism: 4,
    hashLength: 32
  });
}