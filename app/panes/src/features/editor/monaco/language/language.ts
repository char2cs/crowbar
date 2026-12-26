import { MONACO_LANGUAGE_BY_LANGUAGE_ID, type LanguageId } from './language-id'

const PLAINTEXT = 'plaintext'

export function toMonacoLanguageId(languageId: string | null | undefined): string {
  if (!languageId) return PLAINTEXT
  return Object.hasOwn(MONACO_LANGUAGE_BY_LANGUAGE_ID, languageId)
    ? MONACO_LANGUAGE_BY_LANGUAGE_ID[languageId as LanguageId]
    : languageId
}

export function hasGrammar(languageId: string): boolean {
  return (
    Object.hasOwn(MONACO_LANGUAGE_BY_LANGUAGE_ID, languageId) &&
    MONACO_LANGUAGE_BY_LANGUAGE_ID[languageId as LanguageId] !== PLAINTEXT
  )
}
