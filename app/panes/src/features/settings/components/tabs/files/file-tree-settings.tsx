import { FILE_TREE_DENSITY_OPTIONS } from '@/features/file-explorer/lib/row/file-tree-density'
import Section from '@/features/settings/components/row/settings-section'
import { NumberSettingRow } from '@/features/settings/components/tabs/control/number-setting-row'
import { PatternListSettingRow } from '@/features/settings/components/tabs/files/pattern-list-setting-row'
import { RespectGitignoreSettingRow } from '@/features/settings/components/tabs/files/respect-gitignore-setting-row'
import { SelectSettingRow } from '@/features/settings/components/tabs/control/select-setting-row'
import { SwitchSettingRow } from '@/features/settings/components/tabs/control/switch-setting-row'

const DisplaySection = () => (
  <Section title="Display">
    <NumberSettingRow
      setting="fileTreeIndentSize"
      label="Indent Size"
      description="Pixels per nesting level"
      min="8"
      max="32"
    />
    <SelectSettingRow
      setting="fileTreeDensity"
      label="Density"
      description="Choose file tree row spacing"
      options={FILE_TREE_DENSITY_OPTIONS}
    />
    <SwitchSettingRow
      setting="compactFoldersInFileTree"
      label="Compact Folders"
      description="Collapse single-child folder chains"
    />
    <SwitchSettingRow
      setting="showHiddenFilesInFileTree"
      label="Show Hidden Files"
      description="Show dotfiles and hidden directories"
    />
    <RespectGitignoreSettingRow />
  </Section>
)

const FiltersSection = () => (
  <Section title="Filters">
    <PatternListSettingRow
      setting="hiddenFilePatterns"
      label="Hidden Files"
      placeholder="*.log, *.tmp, **/*.bak"
    />
    <PatternListSettingRow
      setting="hiddenDirectoryPatterns"
      label="Hidden Directories"
      placeholder="node_modules, .git, build/"
    />
  </Section>
)

export const FileTreeSettings = () => (
  <div className="space-y-4">
    <DisplaySection />
    <FiltersSection />
  </div>
)
