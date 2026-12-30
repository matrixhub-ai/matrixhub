import {
  describe, expect, it,
} from 'vitest'

import { getRegistryNameInputValue } from './registries.form'

describe('getRegistryNameInputValue', () => {
  it('removes half-width and full-width spaces from typed text', () => {
    expect(getRegistryNameInputValue(' my\u3000 registry ', false)).toBe('myregistry')
  })

  it('leaves text that an input method is still composing', () => {
    expect(getRegistryNameInputValue('中文zhong wen', true)).toBe('中文zhong wen')
  })
})
