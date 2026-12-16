import {
  Button, Group, Paper, Stack, Text, rem,
} from '@mantine/core'
import { SyncJobStatus } from '@matrixhub/api-ts/v1alpha1/sync_policy.pb'
import { IconDownload, IconInfoCircle } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { isModelDownloadActive } from '@/features/models/models.query'

import type { PresetDownload } from '@matrixhub/api-ts/v1alpha1/model.pb'

interface PresetDownloadNoticeProps {
  download: PresetDownload
  onDownload: () => void
}

export function PresetDownloadNotice({
  download, onDownload,
}: PresetDownloadNoticeProps) {
  const { t } = useTranslation()
  const active = isModelDownloadActive(download.jobStatus)
  const failed = download.jobStatus === SyncJobStatus.SYNC_JOB_STATUS_FAILED
    || download.jobStatus === SyncJobStatus.SYNC_JOB_STATUS_STOPPED

  return (
    <Paper
      mt={24}
      py={12}
      pl={12}
      pr={20}
      radius="sm"
      bg="light-dark(#e8f6f9, var(--mantine-primary-color-light))"
    >
      <Group justify="space-between" wrap="nowrap">
        <Group align="flex-start" gap={6} wrap="nowrap">
          <IconInfoCircle
            size={16}
            color="var(--mantine-primary-color-light-color)"
            style={{
              marginTop: rem(2),
              flexShrink: 0,
            }}
            aria-hidden
          />
          <Stack gap={6} role="status">
            <Text size="sm" fw={600} lh={rem(20)} c="var(--mantine-primary-color-light-color)">
              {t(active ? 'model.detail.presetDownload.inProgress' : 'model.detail.presetDownload.title')}
            </Text>
            <Text size="sm" lh={rem(20)}>
              {t(failed
                ? 'model.detail.presetDownload.failed'
                : active
                  ? 'model.detail.presetDownload.wait'
                  : 'model.detail.presetDownload.description')}
            </Text>
          </Stack>
        </Group>
        <Button
          fw="normal"
          radius="var(--app-size-radius-mmd)"
          leftSection={<IconDownload size={16} />}
          styles={{
            section: { marginInlineEnd: rem(6) },
            root: { flexShrink: 0 },
          }}
          onClick={onDownload}
        >
          {t('model.detail.download')}
        </Button>
      </Group>
    </Paper>
  )
}
