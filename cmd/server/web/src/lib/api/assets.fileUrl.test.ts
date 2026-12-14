import { describe, expect, it } from 'vitest'
import { assetApi } from './assets'

describe('assetApi.fileUrl', () => {
  it('returns the default file path for preview', () => {
    expect(assetApi.fileUrl('abc')).toMatch(/\/api\/v1\/assets\/abc\/file$/)
  })

  it('adds download=1 when requesting an original download', () => {
    expect(assetApi.fileUrl('abc', { download: true })).toMatch(
      /\/api\/v1\/assets\/abc\/file\?download=1$/
    )
  })
})
