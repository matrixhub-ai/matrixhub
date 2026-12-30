import { Box } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { getRouteApi } from '@tanstack/react-router'

import { MarkdownViewer } from '@/features/file-viewer/components/MarkdownViewer.tsx'
import { modelQueryOptions } from '@/features/models/models.query'
import { EmptyStatePrompt } from '@/shared/components/EmptyStatePrompt.tsx'

const { useParams } = getRouteApi('/(auth)/(app)/projects_/$projectId/models/$modelId')

export function ModelReadmePage() {
  const {
    projectId, modelId,
  } = useParams()
  const { data: model } = useSuspenseQuery(modelQueryOptions(projectId, modelId))

  return (
    <Box pt={20}>
      {
        model.readmeContent
          ? <MarkdownViewer content={model.readmeContent} />
          : <EmptyStatePrompt />
      }
    </Box>
  )
}
