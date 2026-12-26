import { describe, expect, it } from 'vitest'
import {
  scopeCategory,
  structuralScopeCategory,
} from '@/features/editor/monaco/theme/scope-category'

describe('scope classification', () => {
  it.each([
    [['source.ts', 'meta.class.ts', 'entity.name.type.class.ts'], 'type'],
    [['source.python', 'meta.class.python', 'entity.other.inherited-class.python'], 'type'],
    [['source.ts', 'meta.type.annotation.ts', 'support.type.primitive.ts'], 'type'],
    [['source.go', 'entity.name.function.support.go'], 'function'],
    [['source.python', 'meta.function-call.python', 'support.function.builtin.python'], 'function'],
    [
      ['source.python', 'meta.member.access.python', 'meta.function-call.generic.python'],
      'function',
    ],
    [['source.go', 'variable.other.constant.go'], 'constant'],
    [['source.hcl.terraform', 'meta.block.hcl', 'variable.other.enummember.hcl'], 'constant'],
    [['source.go', 'constant.language.null.go'], 'constant'],
    [['source.go', 'variable.other.property.go'], 'property'],
    [['source.hcl.terraform', 'meta.block.hcl', 'variable.other.member.hcl'], 'property'],
    [['source.python', 'meta.member.access.python', 'meta.attribute.python'], 'property'],
    [['source.json', 'support.type.property-name.json'], 'property'],
    [['text.html.erb', 'meta.tag.structure.li.start.html', 'entity.name.tag.html'], 'tag'],
    [
      ['text.html.erb', 'meta.attribute.class.html', 'entity.other.attribute-name.html'],
      'attribute',
    ],
    [['source.go', 'variable.parameter.go'], 'variable'],
    [['source.go', 'variable.other.go'], 'variable'],
    [['source.ts', 'meta.class.ts', 'variable.other.readwrite.ts'], 'variable'],
  ])('classifies %j as %s', (scopes, expected) => {
    expect(scopeCategory(scopes)).toBe(expected)
  })

  it.each([
    [['source.ts', 'meta.var.expr.ts', 'storage.type.ts']],
    [['source.go', 'storage.type.string.go']],
    [['source.sql', 'keyword.other.DML.sql']],
    [['source.sql', 'string.quoted.single.sql']],
    [['source.go', 'constant.numeric.decimal.go']],
    [['source.ts', 'punctuation.definition.block.ts']],
    [['source.hcl', 'keyword.operator.accessor.hcl']],
    [['source.python', 'variable.language.special.self.python']],
    [['source.python', 'meta.function-call.python', 'meta.function-call.arguments.python']],
    [['text.html.erb', 'meta.embedded.line.erb', 'source.ruby']],
    [['source.dockerfile']],
  ])('leaves %j to Monaco', (scopes) => {
    expect(scopeCategory(scopes)).toBeNull()
  })

  it('never re-colors inside a comment, even when a doc grammar names a type', () => {
    const scopes = [
      'source.js',
      'comment.block.documentation.js',
      'entity.name.type.instance.jsdoc',
    ]
    expect(scopeCategory(scopes)).toBeNull()
  })

  it.each([
    [['source.nix', 'keyword.other.nix'], 'keyword'],
    [['source.nix', 'storage.type.function.nix'], 'keyword'],
    [['source.nix', 'keyword.operator.nix'], 'operator'],
    [['source.nix', 'string.quoted.double.nix'], 'string'],
    [['source.nix', 'constant.numeric.nix'], 'number'],
    [['source.nix', 'comment.line.number-sign.nix'], 'comment'],
    [['source.nix', 'entity.name.function.nix'], 'function'],
  ])('also classifies %j as %s where Monaco has no grammar', (scopes, expected) => {
    expect(structuralScopeCategory(scopes)).toBe(expected)
  })

  it('takes the innermost scope over its container', () => {
    const scopes = [
      'source.python',
      'meta.function-call.generic.python',
      'punctuation.definition.arguments.begin.python',
    ]
    expect(scopeCategory(scopes)).toBeNull()
  })
})
