import {
  MARKDOWN_FONT_SIZE_MAX,
  MARKDOWN_FONT_SIZE_MIN,
  MARKDOWN_FONT_SIZE_STEP,
} from '@/features/settings/lib/appearance/markdown-font-size'
import { NumberSettingRow } from '../control/number-setting-row'

const ariaLabelOf = (size: number) => `Markdown font size: ${size} pixels`

export function MarkdownFontSizeRow() {
  return (
    <NumberSettingRow
      setting="markdownFontSize"
      label="Markdown Font Size"
      description="Base text size for the rich markdown editor, in pixels"
      min={String(MARKDOWN_FONT_SIZE_MIN)}
      max={String(MARKDOWN_FONT_SIZE_MAX)}
      step={String(MARKDOWN_FONT_SIZE_STEP)}
      ariaLabelOf={ariaLabelOf}
    />
  )
}
