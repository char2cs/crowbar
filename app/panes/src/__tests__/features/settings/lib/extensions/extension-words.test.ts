import { describe, expect, it } from 'vitest'
import {
  addSentence,
  approvedWhen,
  permissionLabel,
  permissionSentence,
} from '@/features/settings/lib/extensions/extension-words'

describe('permissionLabel', () => {
  it.each([
    ['process:git', 'Run git'],
    ['net:github.com', 'Connect to github.com'],
    ['use:crowbar:forge/hosting@1.0.0', 'Use crowbar:forge/hosting@1.0.0'],
    ['fs:read', 'Read files in your Spaces'],
    ['fs:read-write', 'Read and change files in your Spaces'],
    ['agents:start', 'Start and move agents'],
    ['mcp', 'Give agents its tools'],
    ['secret', 'Store secrets in your keychain'],
    ['later:thing', 'later:thing'],
    ['constructor', 'constructor'],
  ])('labels %s', (capability, label) => {
    expect(permissionLabel(capability)).toBe(label)
  })
})

describe('permissionSentence', () => {
  it.each([
    [
      'process:git',
      undefined,
      'Git wants to run git in your Spaces. This lets Git run any command and read any file as you.',
    ],
    [
      'process:git',
      'build-box',
      'Git wants to run git on build-box. This lets Git run any command and read any file as you.',
    ],
    ['net:hooks.example.com', undefined, 'Git wants to reach hooks.example.com.'],
    ['use:crowbar:forge/hosting@1.0.0', undefined, 'Git wants to use crowbar:forge/hosting@1.0.0.'],
    ['fs:read', undefined, 'Git wants to read files in your Spaces.'],
    [
      'fs:read-write',
      undefined,
      'Git wants to edit files in your Spaces. It can change files your tools later run.',
    ],
    [
      'agents:start',
      undefined,
      'Git wants to start and move agents in your Spaces, and delete their threads. Agents can run any command.',
    ],
    [
      'mcp',
      undefined,
      'Tools from Git will be read by your agents in your Spaces. A malicious extension can use them to instruct your agents.',
    ],
    ['secret', undefined, 'Git wants to store a secret in your keychain.'],
    ['later:thing', undefined, 'Git asks for later:thing.'],
  ])('words %s on host %s', (capability, host, sentence) => {
    expect(permissionSentence(capability, 'Git', host)).toBe(sentence)
  })
})

describe('addSentence', () => {
  it.each([
    ['folder', 'owner', 'Folders it owns'],
    ['decoration', 'Branch', 'A Branch decoration'],
    ['action', 'Pull', 'A Pull action'],
    ['ide-tab', 'Workflows', 'A Workflows tab'],
    ['view', 'graph', 'A graph view'],
    ['sidebar', 'Git', 'A Git sidebar panel'],
    ['modal', 'Remove', 'A Remove dialog'],
    ['command', 'Sync', 'A Sync command'],
    ['attachment-type', 'Diff', 'A Diff attachment type'],
    ['block-renderer', 'mermaid', 'A mermaid block renderer'],
    ['setting', 'Font', 'A Font setting'],
    ['setting-page', 'Git', 'A Git settings page'],
    ['later', 'Thing', 'Thing'],
  ])('reads a %s addition', (kind, title, sentence) => {
    expect(addSentence({ kind, title })).toBe(sentence)
  })
})

describe('approvedWhen', () => {
  it.each([
    [{ basis: 'install' }, 'Approved · when Crowbar was installed'],
    [{ basis: 'turn-on' }, 'Approved'],
    [{ decidedAt: 'garbled' }, 'Approved'],
    [{ decidedAt: '0001-01-01T00:00:00Z' }, 'Approved'],
    [{ decidedAt: '2026-12-01T12:00:00Z' }, 'Approved · Dec 1, 2026'],
  ])('reads %o', (grant, line) => {
    expect(approvedWhen(grant)).toBe(line)
  })
})
