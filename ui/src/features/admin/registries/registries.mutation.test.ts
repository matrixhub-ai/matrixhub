import { Registries } from '@matrixhub/api-ts/v1alpha1/registry.pb'
import { QueryClient } from '@tanstack/react-query'
import {
  describe,
  expect,
  it,
  vi,
} from 'vitest'

import {
  createRegistryMutationOptions,
  updateRegistryMutationOptions,
} from './registries.mutation'

vi.mock('@/i18n', () => ({ default: { t: (key: string) => key } }))

const duplicate = {
  code: 6,
  message: 'registry with this name already exists',
}

describe('registry mutations', () => {
  it('localizes the duplicate name error on create', async () => {
    vi.spyOn(Registries, 'CreateRegistry').mockRejectedValue(duplicate)
    const client = new QueryClient()

    await expect(
      client.getMutationCache()
        .build(client, createRegistryMutationOptions())
        .execute({ name: 'hf-mirror' }),
    ).rejects.toThrow('routes.admin.registries.errors.nameExists')
  })

  it('localizes the duplicate name error on update', async () => {
    vi.spyOn(Registries, 'UpdateRegistry').mockRejectedValue(duplicate)
    const client = new QueryClient()

    await expect(
      client.getMutationCache()
        .build(client, updateRegistryMutationOptions())
        .execute({
          id: 7,
          name: 'hf-mirror',
        }),
    ).rejects.toThrow('routes.admin.registries.errors.nameExists')
  })
})
