import type { GetModelTreeResponse, Model } from '@matrixhub/api-ts/v1alpha1/model.pb'

// Presets have a catalog size before the first pull. A newly created model has size zero.
export function needsModelTreeCheck(model: Model) {
  return !model.syncedAt && Number(model.size) > 0 && !model.readmeContent?.trim()
}

// Uploads and background pulls can populate the repository without setting syncedAt.
export function isInitialModelTree(tree: GetModelTreeResponse) {
  return (tree.items ?? []).every(file => file.name === '.gitattributes')
}
