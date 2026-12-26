import { hasGrammar } from '@/features/editor/monaco/language/language'
import type { LanguageId } from '@/features/editor/monaco/language/language-id'

const ANGULAR_TEMPLATE_LANGUAGE_ID: LanguageId = 'angular'
const PLAIN_TEXT_LANGUAGE_ID: LanguageId = 'text'

function isAngularTemplatePath(filePath: string): boolean {
  const fileName = filePath.split('/').pop()?.toLowerCase() ?? filePath.toLowerCase()
  return fileName.endsWith('.component.html') || fileName.endsWith('.ng.html')
}

const EXTENSIONS_BY_LANGUAGE: Partial<Record<LanguageId, string[]>> = {
  javascript: ['js', 'mjs', 'cjs'],
  javascriptreact: ['jsx'],
  typescript: ['ts', 'mts', 'cts'],
  typescriptreact: ['tsx'],
  python: ['py'],
  rust: ['rs'],
  go: ['go'],
  java: ['java'],
  c: ['c', 'h'],
  cpp: ['cpp', 'cc', 'cxx', 'hpp', 'hh', 'hxx'],
  csharp: ['cs'],
  ruby: ['rb'],
  php: ['php'],
  html: ['html', 'htm'],
  xml: [
    'xml',
    'xsl',
    'xslt',
    'xsd',
    'dtd',
    'wsdl',
    'svg',
    'plist',
    'csproj',
    'vbproj',
    'fsproj',
    'props',
    'targets',
  ],
  css: ['css'],
  scss: ['scss'],
  sass: ['sass'],
  less: ['less'],
  dockerfile: ['dockerfile'],
  gitignore: ['dockerignore', 'gitignore', 'ignore'],
  diff: ['diff', 'patch'],
  gitattributes: ['gitattributes'],
  json: ['json', 'jsonc'],
  yaml: ['yaml', 'yml'],
  toml: ['toml'],
  markdown: ['md', 'mdx', 'markdown'],
  bash: ['sh', 'bash', 'zsh'],
  swift: ['swift'],
  kotlin: ['kt', 'kts'],
  scala: ['scala'],
  lua: ['lua'],
  nix: ['nix'],
  scheme: ['scm'],
  dart: ['dart'],
  elisp: ['el'],
  elm: ['elm'],
  graphql: ['graphql', 'gql'],
  elixir: ['ex', 'exs'],
  ocaml: ['ml', 'mli'],
  protobuf: ['proto'],
  ql: ['ql', 'qll'],
  sql: ['sql'],
  solidity: ['sol'],
  terraform: ['tf', 'tfvars'],
  zig: ['zig'],
  vue: ['vue'],
  svelte: ['svelte'],
  embedded_template: ['erb'],
  lockfile: ['lock'],
}

const FILENAMES_BY_LANGUAGE: Partial<Record<LanguageId, string[]>> = {
  bash: ['.bashrc', '.zshrc', '.bash_profile', '.profile'],
  gitignore: [
    '.dockerignore',
    '.eslintignore',
    '.fdignore',
    '.gitignore',
    '.ignore',
    '.npmignore',
    '.prettierignore',
    '.rgignore',
    '.stylelintignore',
    '.vscodeignore',
  ],
  gitattributes: ['.gitattributes'],
  dockerfile: ['containerfile', 'dockerfile'],
  go: ['go.mod', 'go.sum', 'go.work'],
}

function invert(table: Partial<Record<LanguageId, string[]>>): Record<string, LanguageId> {
  return Object.fromEntries(
    Object.entries(table).flatMap(([language, keys]) =>
      (keys ?? []).map((key) => [key, language as LanguageId]),
    ),
  )
}

const EXTENSION_TO_LANGUAGE = invert(EXTENSIONS_BY_LANGUAGE)
const FILENAME_TO_LANGUAGE = invert(FILENAMES_BY_LANGUAGE)

function isEnvFileName(fileName: string): boolean {
  return fileName === '.env' || fileName.startsWith('.env.')
}

function getLanguageIdFromExtension(extension: string): string | null {
  const normalized = extension.replace(/^\./, '').toLowerCase()
  return EXTENSION_TO_LANGUAGE[normalized] || null
}

const LANGUAGE_DISPLAY_NAMES: Partial<Record<LanguageId, string>> = {
  [ANGULAR_TEMPLATE_LANGUAGE_ID]: 'Angular Template',
  javascript: 'JavaScript',
  javascriptreact: 'JSX',
  typescript: 'TypeScript',
  typescriptreact: 'TSX',
  python: 'Python',
  rust: 'Rust',
  go: 'Go',
  java: 'Java',
  c: 'C',
  cpp: 'C++',
  csharp: 'C#',
  ruby: 'Ruby',
  php: 'PHP',
  html: 'HTML',
  css: 'CSS',
  diff: 'Diff',
  dotenv: 'Dotenv',
  json: 'JSON',
  yaml: 'YAML',
  toml: 'TOML',
  markdown: 'Markdown',
  bash: 'Bash',
  swift: 'Swift',
  kotlin: 'Kotlin',
  scala: 'Scala',
  lua: 'Lua',
  nix: 'Nix',
  dart: 'Dart',
  elixir: 'Elixir',
  ocaml: 'OCaml',
  sql: 'SQL',
  solidity: 'Solidity',
  zig: 'Zig',
  vue: 'Vue',
  svelte: 'Svelte',
  embedded_template: 'ERB',
  [PLAIN_TEXT_LANGUAGE_ID]: 'Plain Text',
  dockerfile: 'Dockerfile',
  gitattributes: 'Git Attributes',
  graphql: 'GraphQL',
  gitignore: 'Git Ignore',
  scss: 'SCSS',
  sass: 'Sass',
  less: 'Less',
  xml: 'XML',
  restructuredtext: 'reStructuredText',
  fsharp: 'F#',
  clojure: 'Clojure',
  scheme: 'Scheme',
  shell: 'Shell',
  powershell: 'PowerShell',
  batch: 'Batch',
  ini: 'INI',
  protobuf: 'Protocol Buffers',
  ql: 'QL',
  r: 'R',
  terraform: 'Terraform',
  elm: 'Elm',
  elisp: 'Emacs Lisp',
  lockfile: 'Lockfile',
}

export function getLanguageDisplayName(languageId: string): string {
  return (
    (Object.hasOwn(LANGUAGE_DISPLAY_NAMES, languageId) &&
      LANGUAGE_DISPLAY_NAMES[languageId as LanguageId]) ||
    languageId
  )
}

export function getAllLanguages(): Array<{ id: string; displayName: string }> {
  return Object.entries(LANGUAGE_DISPLAY_NAMES)
    .flatMap(([id, displayName]) =>
      id === PLAIN_TEXT_LANGUAGE_ID || hasGrammar(id) ? [{ id, displayName }] : [],
    )
    .sort((a, b) => a.displayName.localeCompare(b.displayName))
}

export function getLanguageIdFromPath(filePath: string): string | null {
  if (isAngularTemplatePath(filePath)) {
    return ANGULAR_TEMPLATE_LANGUAGE_ID
  }

  const fileName = filePath.split('/').pop()?.toLowerCase() || ''
  const normalizedPath = filePath.replace(/\\/g, '/').toLowerCase()
  if (normalizedPath.endsWith('/.git/info/exclude')) {
    return 'gitignore' satisfies LanguageId
  }
  if (normalizedPath.endsWith('/.git/info/attributes')) {
    return 'gitattributes' satisfies LanguageId
  }

  if (isEnvFileName(fileName)) {
    return 'dotenv' satisfies LanguageId
  }

  const fromFilename = FILENAME_TO_LANGUAGE[fileName]
  if (fromFilename) {
    return fromFilename
  }

  const extension = filePath.split('.').pop()?.toLowerCase() || ''
  return getLanguageIdFromExtension(extension)
}
