import en, { type Messages } from './en.ts'
import fr from './fr.ts'

export type Language = 'en' | 'fr'
export type MessageKey = keyof Messages

const catalogs: Record<Language, Messages> = { en, fr }

/** The language to show: French when the browser's first language is, else English. */
export function languageOf(languages: readonly string[]): Language {
  return languages[0]?.toLowerCase().startsWith('fr') ? 'fr' : 'en'
}

/** Fills the {placeholders} of a message. */
export function format(text: string, values: Record<string, string | number> = {}): string {
  return text.replace(/\{(\w+)\}/g, (whole, name: string) =>
    name in values ? String(values[name]) : whole,
  )
}

export type Translate = (key: MessageKey, values?: Record<string, string | number>) => string

export function translator(language: Language): Translate {
  const catalog = catalogs[language]
  return (key, values) => format(catalog[key], values)
}
