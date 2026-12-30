import { isProxyProject } from '@/features/projects/projects.utils'

import type { Model } from '@matrixhub/api-ts/v1alpha1/model.pb'
import type { GetProjectResponse } from '@matrixhub/api-ts/v1alpha1/project.pb'

export function isUnsyncedProxyModel(model: Model, project?: GetProjectResponse) {
  return !model.syncedAt && isProxyProject(project?.registryUrl)
}
