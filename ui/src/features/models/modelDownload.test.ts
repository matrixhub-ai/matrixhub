import {
  describe, expect, it,
} from 'vitest'

import { isUnsyncedProxyModel } from './modelDownload'

describe('model download notice', () => {
  const proxy = { registryUrl: 'https://huggingface.co' }

  it('shows for a proxy model with an omitted or empty sync timestamp', () => {
    expect(isUnsyncedProxyModel({}, proxy)).toBe(true)
    expect(isUnsyncedProxyModel({ syncedAt: '' }, proxy)).toBe(true)
  })

  it('does not depend on size, README content or recommendation status', () => {
    expect(isUnsyncedProxyModel({
      size: '0',
      readmeContent: '# Model',
      popular: false,
    }, proxy)).toBe(true)
  })

  it('hides after a proxy sync succeeds', () => {
    expect(isUnsyncedProxyModel({ syncedAt: '2026-12-01T10:00:00Z' }, proxy)).toBe(false)
  })

  it('hides for local models and unavailable projects even without a sync timestamp', () => {
    const model = {
      size: '1500000000',
      popular: true,
    }

    expect(isUnsyncedProxyModel(model, {})).toBe(false)
    expect(isUnsyncedProxyModel(model, { registryUrl: '  ' })).toBe(false)
    expect(isUnsyncedProxyModel(model, undefined)).toBe(false)
  })
})
