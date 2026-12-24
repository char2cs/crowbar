import type { CodeViewOptions, FileDiffLoadedFiles, FileDiffMetadata } from '@pierre/diffs'
import { MAX_MATERIALIZED_LINES } from '@/review/window/plan/patch-window'
import type { ReviewThread } from '@/review/thread/review-thread'

export const REVIEW_TOKENIZE_MAX_LINE_LENGTH = 2_000

const FILE_CARD_TITLE_MIN_WIDTH = '40%'

const EXPAND_BUTTON_ROOM = '34px'

const FILE_CARD_CSS = `[data-diffs-header] {
  background-color: color-mix(in srgb, var(--rv-surface) 94%, var(--rv-foreground));
  box-shadow: inset 0 -1px 0 var(--rv-border);
}
[data-diffs-header] [data-additions-count] {
  order: -1;
}
[data-separator-wrapper] [data-separator-content] {
  min-width: 0;
  width: calc(100cqi - ${EXPAND_BUTTON_ROOM});
}
[data-diffs-header] [data-header-content] {
  min-width: ${FILE_CARD_TITLE_MIN_WIDTH};
}
[data-diffs-header] [data-metadata],
[data-diffs-header] [data-metadata] ::slotted(*) {
  min-width: 0;
}`

const FILE_CARD_GAP = 12

const EXPANSION_LINE_COUNT = 20

export function reviewCodeViewOptions(
  diffStyle: 'split' | 'unified',
  loadDiffFiles: (fileDiff: FileDiffMetadata) => Promise<FileDiffLoadedFiles>,
): CodeViewOptions<ReviewThread, undefined> {
  return {
    stickyHeaders: true,
    tokenizeMaxLineLength: REVIEW_TOKENIZE_MAX_LINE_LENGTH,
    tokenizeMaxLength: MAX_MATERIALIZED_LINES,
    enableLineSelection: true,
    enableGutterUtility: true,
    diffStyle,
    unsafeCSS: FILE_CARD_CSS,
    layout: { paddingTop: FILE_CARD_GAP, paddingBottom: FILE_CARD_GAP, gap: FILE_CARD_GAP },
    loadDiffFiles,
    expansionLineCount: EXPANSION_LINE_COUNT,
  }
}
