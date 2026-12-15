import { readdirSync, readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'

const messagesDir = dirname(fileURLToPath(import.meta.url))

function readLocaleKeys(filename: string): Set<string> {
  const raw = readFileSync(join(messagesDir, filename), 'utf8')
  const messages = JSON.parse(raw) as Record<string, unknown>
  return new Set(Object.keys(messages))
}

describe('locale message keys', () => {
  it('every locale file has the same keys as en.json', () => {
    const enKeys = readLocaleKeys('en.json')
    const localeFiles = readdirSync(messagesDir).filter(
      (name) => name.endsWith('.json') && name !== 'en.json',
    )

    expect(localeFiles.length).toBeGreaterThan(0)

    for (const file of localeFiles) {
      const keys = readLocaleKeys(file)
      const missing = [...enKeys].filter((key) => !keys.has(key)).sort()
      const extra = [...keys].filter((key) => !enKeys.has(key)).sort()

      expect(missing, `${file} is missing keys from en.json`).toEqual([])
      expect(extra, `${file} has keys not present in en.json`).toEqual([])
    }
  })
})
