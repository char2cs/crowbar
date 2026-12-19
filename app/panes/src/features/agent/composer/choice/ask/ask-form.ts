import { FIELD_KIND, type FormField } from '@/features/agent/composer/choice/flow/form-field'
import type { FormValues } from '@/features/agent/composer/choice/flow/form-values'

export const DECLINE_OPTION = 'decline'
export const ACCEPT_OPTION = 'accept'

const TEXT_TYPE = 'string'
const SCALAR_KINDS = [FIELD_KIND.number, FIELD_KIND.integer, FIELD_KIND.boolean] as const

type Raw = Record<string, unknown>
const isRaw = (value: unknown): value is Raw =>
  typeof value === 'object' && value !== null && !Array.isArray(value)
const isString = (value: unknown): value is string => typeof value === 'string'
const isBoolean = (value: unknown): value is boolean => typeof value === 'boolean'
const num = (value: unknown) => (typeof value === 'number' ? value : undefined)
const isNumeric = (field: FormField) =>
  field.kind === FIELD_KIND.number || field.kind === FIELD_KIND.integer

function choices(prop: Raw): FormField['options'] {
  if (Array.isArray(prop.enum)) {
    return prop.enum.map((value) => ({ value: String(value), label: String(value) }))
  }
  if (!Array.isArray(prop.oneOf)) return undefined
  const rows = prop.oneOf.filter((row): row is Raw => isRaw(row) && 'const' in row)
  if (rows.length === 0 || rows.length !== prop.oneOf.length) return undefined
  return rows.map((row) => ({
    value: String(row.const),
    label: isString(row.title) ? row.title : String(row.const),
  }))
}

function fieldKind(type: unknown, options: FormField['options']): FormField['kind'] | undefined {
  const textual = type === TEXT_TYPE
  const mayBeChoice = textual || type === undefined
  if (options && mayBeChoice) return FIELD_KIND.choice
  if (textual) return FIELD_KIND.text
  return SCALAR_KINDS.find((kind) => kind === type)
}

function parseField(key: string, prop: unknown, required: Set<string>): FormField | null {
  if (!isRaw(prop)) return null
  const options = choices(prop)
  const kind = fieldKind(prop.type, options)
  if (!kind) return null
  const hasDefault = isString(prop.default) || isBoolean(prop.default)
  return {
    key,
    kind,
    required: required.has(key),
    options,
    label: isString(prop.title) ? prop.title : key,
    description: isString(prop.description) ? prop.description : undefined,
    initial: hasDefault ? (prop.default as string | boolean) : undefined,
    min: num(prop.minimum),
    max: num(prop.maximum),
    minLength: num(prop.minLength),
    maxLength: num(prop.maxLength),
  }
}

function parseJson(text: string): unknown {
  try {
    return JSON.parse(text)
  } catch {
    return null
  }
}

export function parseForm(schema: string | undefined): FormField[] | null {
  if (!schema) return null
  const root = parseJson(schema)
  if (!isRaw(root) || !isRaw(root.properties)) return null
  const required = new Set(Array.isArray(root.required) ? root.required : [])
  const fields = Object.entries(root.properties).map(([key, prop]) =>
    parseField(key, prop, required),
  )
  if (fields.length === 0 || fields.some((field) => field === null)) return null
  return fields as FormField[]
}

export function initialValues(fields: FormField[]): FormValues {
  return Object.fromEntries(
    fields.map((field) => [
      field.key,
      field.initial ?? (field.kind === FIELD_KIND.boolean ? false : ''),
    ]),
  )
}

function numberError(field: FormField, text: string): string {
  const value = Number(text)
  if (Number.isNaN(value)) return `${field.label} must be a number`
  if (field.kind === FIELD_KIND.integer && !Number.isInteger(value))
    return `${field.label} must be a whole number`
  if (field.min !== undefined && value < field.min)
    return `${field.label} must be at least ${field.min}`
  if (field.max !== undefined && value > field.max)
    return `${field.label} must be at most ${field.max}`
  return ''
}

function textError(field: FormField, text: string): string {
  if (isNumeric(field)) return numberError(field, text)
  const { minLength, maxLength } = field
  if (minLength !== undefined && text.length < minLength)
    return `${field.label} needs at least ${minLength} characters`
  if (maxLength !== undefined && text.length > maxLength)
    return `${field.label} takes at most ${maxLength} characters`
  return ''
}

function fieldIssue(field: FormField, value: string | boolean, requiredMessage: string): string {
  if (isBoolean(value)) return ''
  const text = value.trim()
  if (text === '') return field.required ? requiredMessage : ''
  return textError(field, text)
}

export function fieldError(field: FormField, value: string | boolean): string {
  return fieldIssue(field, value, `${field.label} is required`)
}

export function shortFieldError(field: FormField, value: string | boolean): string {
  return fieldIssue(field, value, 'Required')
}

function contentEntry(field: FormField, value: string | boolean): [string, unknown][] {
  if (isBoolean(value)) return [[field.key, value]]
  if (value.trim() === '') return []
  return [[field.key, isNumeric(field) ? Number(value) : value]]
}

export function formContent(fields: FormField[], values: FormValues): Record<string, unknown> {
  return Object.fromEntries(fields.flatMap((field) => contentEntry(field, values[field.key])))
}
