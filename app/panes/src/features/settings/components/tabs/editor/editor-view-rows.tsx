import { RenderWhitespaceSettingRow } from './render-whitespace-setting-row'
import { SwitchSettingRow } from '../control/switch-setting-row'

export function EditorViewRows() {
  return (
    <>
      <SwitchSettingRow
        setting="wordWrap"
        label="Word Wrap"
        description="Wrap lines that exceed viewport width"
      />
      <SwitchSettingRow
        setting="lineNumbers"
        label="Line Numbers"
        description="Show line numbers in the editor"
      />
      <RenderWhitespaceSettingRow />
      <SwitchSettingRow
        setting="renderIndentGuides"
        label="Indent Guides"
        description="Show vertical guides for indentation levels"
      />
      <SwitchSettingRow
        setting="semanticHighlighting"
        label="Semantic Highlighting"
        description="Color functions, types, and properties using language servers and grammars"
      />
      <SwitchSettingRow
        setting="highlightOccurrences"
        label="Highlight Occurrences"
        description="Highlight visible matches for the word under the cursor"
      />
    </>
  )
}
