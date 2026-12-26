import Section from '../../form/settings-section'
import { EditorBehaviourRows } from './editor-behaviour-rows'
import { EditorTypographyRows } from './editor-typography-rows'
import { EditorViewRows } from './editor-view-rows'
import { MarkdownFontSizeRow } from './markdown-font-size-row'

export const EditorSettings = () => (
  <div className="space-y-4">
    <Section title="Editor">
      <EditorTypographyRows />
      <EditorViewRows />
      <EditorBehaviourRows />
    </Section>
    <Section title="Markdown">
      <MarkdownFontSizeRow />
    </Section>
  </div>
)
