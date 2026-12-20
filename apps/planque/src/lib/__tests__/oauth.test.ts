import { describe, expect, it } from 'vitest'
import { generateCodeChallenge, sha256Fallback } from '../oauth'

function toHex(bytes: Uint8Array): string {
  return Array.from(bytes)
    .map((b) => b.toString(16).padStart(2, '0'))
    .join('')
}

describe('sha256Fallback (FIPS 180-4)', () => {
  const enc = new TextEncoder()

  it('hash de la chaîne vide', () => {
    expect(toHex(sha256Fallback(enc.encode('')))).toBe(
      'e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855',
    )
  })

  it('hash du vecteur "abc"', () => {
    expect(toHex(sha256Fallback(enc.encode('abc')))).toBe(
      'ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad',
    )
  })

  it('hash multi-blocs FIPS 180-4', () => {
    expect(
      toHex(
        sha256Fallback(
          enc.encode('abcdbcdecdefdefgefghfghighijhijkijkljklmklmnlmnomnopnopq'),
        ),
      ),
    ).toBe('248d6a61d20638b8e5c026930c3e6039a33ce45964ff2167f6ecedd419db06c1')
  })

  it('génère le code_challenge RFC 7636 Appendix B via S256', async () => {
    const verifier = 'dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk'
    expect(await generateCodeChallenge(verifier)).toBe(
      'E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM',
    )
  })
})
