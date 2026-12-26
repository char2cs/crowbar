import { useRef } from 'react'
import { Plate, PlateContent } from 'platejs/react'
import { usePreservedScroll } from '@/features/editor/hooks/use-preserved-scroll'
import { LinkWorkspaceContext } from '@/lib/markdown/markdown-link'
import { MarkdownAssetContext } from '../asset/markdown-asset'
import { MarkdownFrontmatterBanner } from './markdown-frontmatter-banner'
import type { RichMarkdownDocument } from '../source/rich-markdown-document'
import { useMarkdownSync } from './use-markdown-sync'
import './markdown-editor.css'

export function RichMarkdownEditor(props: RichMarkdownDocument) {
  const { scrollKey, content, asset, linkWorkspace, readOnly } = props
  const { editor, frontmatterText, onChange } = useMarkdownSync(props)
  const scrollRef = useRef<HTMLDivElement>(null)
  usePreservedScroll(scrollRef, { key: scrollKey, isContentReady: content !== null })

  return (
    <MarkdownAssetContext.Provider value={asset}>
      <LinkWorkspaceContext value={linkWorkspace}>
        <Plate editor={editor} onChange={onChange}>
          <div
            ref={scrollRef}
            className="crowbar-markdown-editor flex h-full flex-col overflow-y-auto"
            data-selectable
          >
            {frontmatterText && <MarkdownFrontmatterBanner frontmatter={frontmatterText} />}
            <PlateContent
              className="outline-none"
              placeholder="Write…"
              readOnly={readOnly}
              spellCheck={false}
              autoCorrect="off"
            />
          </div>
        </Plate>
      </LinkWorkspaceContext>
    </MarkdownAssetContext.Provider>
  )
}
