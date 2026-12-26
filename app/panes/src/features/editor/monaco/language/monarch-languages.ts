import { languages } from 'monaco-editor/esm/vs/editor/editor.api.js'

const IGNORE_FILES = [
  '.gitignore',
  '.dockerignore',
  '.ignore',
  '.npmignore',
  '.eslintignore',
  '.prettierignore',
  '.stylelintignore',
  '.vscodeignore',
  '.rgignore',
  '.fdignore',
]

const TOKEN = {
  keyword: 'keyword',
  comment: 'comment',
  string: 'string',
  stringEscape: 'string.escape',
  stringInvalid: 'string.invalid',
  regexp: 'regexp',
  attribute: 'attribute',
  operator: 'operator',
  key: 'key',
  type: 'type',
  number: 'number',
  constant: 'constant',
  delimiter: 'delimiter',
} as const

const STATE = {
  pop: '@pop',
  push: '@push',
  comment: '@comment',
  string: '@string',
} as const

type LanguageDefinition = languages.ILanguageExtensionPoint & {
  extensions: string[]
  aliases: string[]
  tokenizer: languages.IMonarchLanguage['tokenizer']
}

const ZIG_KEYWORDS =
  /\b(addrspace|align|allowzero|and|anyframe|anytype|asm|async|await|break|callconv|catch|comptime|const|continue|defer|else|enum|errdefer|error|export|extern|fn|for|if|inline|linksection|noalias|noinline|nosuspend|opaque|or|orelse|packed|pub|resume|return|struct|suspend|switch|test|threadlocal|try|union|unreachable|usingnamespace|var|volatile|while)\b/

const ZIG_SIZED_TYPES = /\b[ui](8|16|32|64|128|size)\b/

const ZIG_NAMED_TYPES =
  /\b(f16|f32|f64|f80|f128|bool|void|noreturn|type|anyerror|comptime_int|comptime_float)\b/

const ZIG_NUMBER = /\b0x[0-9a-fA-F_]+\b|\b\d[\d_]*(\.\d[\d_]*)?\b/

const STRING_STATE: languages.IMonarchLanguageRule[] = [
  [/[^\\"]+/, TOKEN.string],
  [/\\./, TOKEN.stringEscape],
  [/"/, TOKEN.string, STATE.pop],
]

const DIFF: LanguageDefinition = {
  id: 'diff',
  extensions: ['.diff', '.patch'],
  aliases: ['Diff', 'diff', 'patch'],
  tokenizer: {
    root: [
      [/^@@.*$/, TOKEN.keyword],
      [/^diff --git.*$/, TOKEN.keyword],
      [/^index\s.*$/, TOKEN.comment],
      [/^---.*$/, TOKEN.comment],
      [/^\+\+\+.*$/, TOKEN.comment],
      [/^\+.*/, TOKEN.string],
      [/^-.*/, TOKEN.regexp],
    ],
  },
}

const GITIGNORE: LanguageDefinition = {
  id: 'gitignore',
  extensions: IGNORE_FILES,
  aliases: ['Git Ignore', 'gitignore', 'ignore'],
  filenames: IGNORE_FILES,
  tokenizer: {
    root: [
      [/^\s*#.*$/, TOKEN.comment],
      [/^\s*!/, TOKEN.keyword],
      [/\\[# !]/, TOKEN.stringEscape],
      [/[/?*[\]]/, TOKEN.operator],
      [/[^/?*[\]\s]+/, TOKEN.string],
    ],
  },
}

const GITATTRIBUTES: LanguageDefinition = {
  id: 'gitattributes',
  extensions: ['.gitattributes'],
  aliases: ['Git Attributes', 'gitattributes'],
  filenames: ['.gitattributes'],
  tokenizer: {
    root: [
      [/^\s*#.*$/, TOKEN.comment],
      [/^\s*\[attr\][^\s]+/, TOKEN.attribute],
      [/^\S+/, TOKEN.string],
      [/[!-](?=[A-Za-z0-9_.-])/, TOKEN.operator],
      [/[A-Za-z0-9_.-]+(?==)/, TOKEN.key],
      [/=/, TOKEN.operator],
      [/[A-Za-z0-9_.-]+/, TOKEN.key],
    ],
  },
}

const TOML: LanguageDefinition = {
  id: 'toml',
  extensions: ['.toml'],
  aliases: ['TOML', 'toml'],
  tokenizer: {
    root: [
      [/^\s*#.*$/, TOKEN.comment],
      [/\[[^\]]+\]/, TOKEN.type],
      [/^\s*[A-Za-z0-9_.-]+(?=\s*=)/, TOKEN.key],
      [/".*?"/, TOKEN.string],
      [/'[^']*'/, TOKEN.string],
      [/\b(true|false)\b/, TOKEN.keyword],
      [/\b\d+(\.\d+)?\b/, TOKEN.number],
    ],
  },
}

const ZIG: LanguageDefinition = {
  id: 'zig',
  extensions: ['.zig'],
  aliases: ['Zig', 'zig'],
  tokenizer: {
    root: [
      [/\/\/.*$/, TOKEN.comment],
      [/\/\*/, TOKEN.comment, STATE.comment],
      [/"([^"\\]|\\.)*$/, TOKEN.stringInvalid],
      [/"/, TOKEN.string, STATE.string],
      [/'([^'\\]|\\.)*'/, TOKEN.string],
      [ZIG_KEYWORDS, TOKEN.keyword],
      [/\b(true|false|null|undefined)\b/, TOKEN.constant],
      [ZIG_SIZED_TYPES, TOKEN.type],
      [ZIG_NAMED_TYPES, TOKEN.type],
      [/@[A-Za-z_][\w]*/, TOKEN.keyword],
      [ZIG_NUMBER, TOKEN.number],
    ],
    comment: [
      [/[^*/]+/, TOKEN.comment],
      [/\*\//, TOKEN.comment, STATE.pop],
      [/[*/]/, TOKEN.comment],
    ],
    string: STRING_STATE,
  },
}

const ELM: LanguageDefinition = {
  id: 'elm',
  extensions: ['.elm'],
  aliases: ['Elm', 'elm'],
  tokenizer: {
    root: [
      [/--.*$/, TOKEN.comment],
      [/\{-/, TOKEN.comment, STATE.comment],
      [/"([^"\\]|\\.)*$/, TOKEN.stringInvalid],
      [/"/, TOKEN.string, STATE.string],
      [/'([^'\\]|\\.)*'/, TOKEN.string],
      [
        /\b(alias|as|case|else|exposing|if|import|in|infix|let|module|of|port|then|type|where)\b/,
        TOKEN.keyword,
      ],
      [/\b(True|False)\b/, TOKEN.constant],
      [/\b[A-Z][\w']*/, TOKEN.type],
      [/\b\d+(\.\d+)?\b/, TOKEN.number],
    ],
    comment: [
      [/[^{-]+/, TOKEN.comment],
      [/\{-/, TOKEN.comment, STATE.push],
      [/-\}/, TOKEN.comment, STATE.pop],
      [/[{-]/, TOKEN.comment],
    ],
    string: STRING_STATE,
  },
}

const ELISP: LanguageDefinition = {
  id: 'elisp',
  extensions: ['.el'],
  aliases: ['Emacs Lisp', 'elisp'],
  tokenizer: {
    root: [
      [/;.*/, TOKEN.comment],
      [/"([^"\\]|\\.)*$/, TOKEN.stringInvalid],
      [/"/, TOKEN.string, STATE.string],
      [
        /\b(defun|defmacro|defvar|defcustom|defgroup|defconst|let|let\*|lambda|if|when|unless|cond|pcase|progn|save-excursion|interactive|setq|setq-local|require|provide|use-package)\b/,
        TOKEN.keyword,
      ],
      [/\b(nil|t)\b/, TOKEN.constant],
      [/:[A-Za-z0-9_-]+/, TOKEN.type],
      [/\b\d+(\.\d+)?\b/, TOKEN.number],
      [/[()'`,#]/, TOKEN.delimiter],
    ],
    string: STRING_STATE,
  },
}

const LOCKFILE: LanguageDefinition = {
  id: 'lockfile',
  extensions: ['.lock'],
  aliases: ['Lockfile', 'lockfile'],
  tokenizer: {
    root: [
      [/^\s*#.*$/, TOKEN.comment],
      [/^\s*("[^"]+"|'[^']+'|[^:\s][^:]*)(?=:)/, TOKEN.key],
      [/"([^"\\]|\\.)*"/, TOKEN.string],
      [/'([^'\\]|\\.)*'/, TOKEN.string],
      [/\b(true|false|null)\b/, TOKEN.constant],
      [/\b\d+(\.\d+)?\b/, TOKEN.number],
      [/[{}[\],:]/, TOKEN.delimiter],
    ],
  },
}

const OCAML: LanguageDefinition = {
  id: 'ocaml',
  extensions: ['.ml', '.mli'],
  aliases: ['OCaml', 'ocaml'],
  tokenizer: {
    root: [
      [/\(\*/, TOKEN.comment, STATE.comment],
      [/"([^"\\]|\\.)*$/, TOKEN.stringInvalid],
      [/"/, TOKEN.string, STATE.string],
      [
        /\b(let|in|rec|type|module|open|match|with|function|fun|if|then|else|struct|sig|end)\b/,
        TOKEN.keyword,
      ],
      [/\b(true|false)\b/, TOKEN.constant],
      [/\b\d+(\.\d+)?\b/, TOKEN.number],
    ],
    comment: [
      [/[^(*]+/, TOKEN.comment],
      [/\*\)/, TOKEN.comment, STATE.pop],
      [/[(*)]/, TOKEN.comment],
    ],
    string: STRING_STATE,
  },
}

const LANGUAGE_DEFINITIONS: LanguageDefinition[] = [
  DIFF,
  GITIGNORE,
  GITATTRIBUTES,
  TOML,
  ZIG,
  ELM,
  ELISP,
  LOCKFILE,
  OCAML,
]

function registerLanguage({ tokenizer, ...registration }: LanguageDefinition): void {
  const registered = languages.getLanguages().some((language) => language.id === registration.id)
  if (!registered) languages.register(registration)
  languages.setMonarchTokensProvider(registration.id, { tokenizer })
}

export function registerMonarchLanguages(): void {
  LANGUAGE_DEFINITIONS.forEach(registerLanguage)
}
