import { describe, expect, it } from 'vitest'
import {
  getBaseName,
  getDirName,
  getPathSeparator,
  getRelativePath,
  joinPath,
  normalizePath,
  pathStartsWithRoot,
  stripTrailingPathSeparators,
} from '@/lib/file/file-paths'

describe('file-paths', () => {
  it.each([
    ['C:\\a\\b', 'C:/a/b'],
    ['/a/b', '/a/b'],
  ])('normalizePath(%s)', (input, expected) => {
    expect(normalizePath(input)).toBe(expected)
  })

  it.each([
    ['/a/b/', '/a/b'],
    ['/', '/'],
    ['C:\\', 'C:\\'],
    ['a\\b\\\\', 'a\\b'],
  ])('stripTrailingPathSeparators(%s)', (input, expected) => {
    expect(stripTrailingPathSeparators(input)).toBe(expected)
  })

  it.each([
    ['/a/b', '/'],
    ['a\\b', '\\'],
    ['C:/a', '\\'],
  ])('getPathSeparator(%s)', (input, expected) => {
    expect(getPathSeparator(input)).toBe(expected)
  })

  it.each([
    [['/a', 'b', 'c'], '/a/b/c'],
    [['/a/', '/b/'], '/a/b'],
    [['/a', '', '//'], '/a'],
    [['C:\\a', 'b'], 'C:\\a\\b'],
  ])('joinPath(%j)', ([parent, ...segments], expected) => {
    expect(joinPath(parent, ...segments)).toBe(expected)
  })

  it.each([
    ['/a/b/c.ts', undefined, 'c.ts'],
    ['/a/b/', undefined, 'b'],
    ['/', undefined, 'Untitled'],
    ['/', 'root', 'root'],
  ])('getBaseName(%s)', (input, fallback, expected) => {
    expect(getBaseName(input, fallback)).toBe(expected)
  })

  it.each([
    ['/a/b/c', '/a/b'],
    ['/a', '/'],
    ['C:\\a', 'C:\\'],
    ['file', ''],
  ])('getDirName(%s)', (input, expected) => {
    expect(getDirName(input)).toBe(expected)
  })

  it.each([
    ['/a/b', '/a', true],
    ['/a', '/a/', true],
    ['/ab', '/a', false],
    ['C:\\Users\\X', 'c:\\users', true],
  ])('pathStartsWithRoot(%s, %s)', (full, root, expected) => {
    expect(pathStartsWithRoot(full, root)).toBe(expected)
  })

  it.each([
    ['/a/b/c', '/a', 'b/c'],
    ['/a', '/a', ''],
    ['/x/y', '/a', '/x/y'],
    ['/x/y', null, '/x/y'],
    ['/a/b', '/', 'a/b'],
  ])('getRelativePath(%s, %s)', (full, root, expected) => {
    expect(getRelativePath(full, root)).toBe(expected)
  })
})
