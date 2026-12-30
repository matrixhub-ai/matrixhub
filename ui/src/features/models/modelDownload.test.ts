import {
  describe, expect, it,
} from 'vitest'

import { isInitialModelTree, needsModelTreeCheck } from './modelDownload'

describe('model download notice', () => {
  it('checks models with catalog metadata even if their recommendation has been removed', () => {
    expect(needsModelTreeCheck({
      size: '1500000000',
      syncedAt: '',
      readmeContent: '',
      popular: false,
    })).toBe(true)
  })

  it('skips new, synchronized and documented models', () => {
    expect(needsModelTreeCheck({})).toBe(false)
    expect(needsModelTreeCheck({
      size: '0',
      popular: true,
    })).toBe(false)
    expect(needsModelTreeCheck({
      size: '100',
      syncedAt: '2026-12-01T10:00:00Z',
    })).toBe(false)
    expect(needsModelTreeCheck({
      size: '100',
      readmeContent: '# Model',
    })).toBe(false)
  })

  it('accepts an empty root or just the initial Git attributes', () => {
    expect(isInitialModelTree({})).toBe(true)
    expect(isInitialModelTree({ items: [] })).toBe(true)
    expect(isInitialModelTree({ items: [{ name: '.gitattributes' }] })).toBe(true)
  })

  it('keeps existing files and directories accessible without a README or sync timestamp', () => {
    expect(isInitialModelTree({
      items: [{ name: '.gitattributes' }, { name: 'model.safetensors' }],
    })).toBe(false)
    expect(isInitialModelTree({ items: [{ name: 'tokenizer' }] })).toBe(false)
  })
})
