import {
  Button, Group, Paper, Stack, Text, rem,
} from '@mantine/core'
import { IconDownload, IconInfoCircle } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

interface PresetDownloadNoticeProps {
  onDownload: () => void
}

export function PresetDownloadNotice({
  onDownload,
}: PresetDownloadNoticeProps) {
  const { t } = useTranslation()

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
              {t('model.detail.downloadNotice.title')}
            </Text>
            <Text size="sm" lh={rem(20)}>
              {t('model.detail.downloadNotice.description')}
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
