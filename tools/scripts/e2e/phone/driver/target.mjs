const WORDS = {
  id: 'id',
  idStart: 'id from',
  label: 'label',
  says: 'label with',
  role: 'role',
  value: 'value',
  state: 'state',
  place: 'place',
}

export const targetOf = (target) => (typeof target === 'string' ? { label: target } : target)

export function nameOf(target) {
  const said = Object.entries(targetOf(target))
  return said.map(([key, value]) => `${WORDS[key]} “${value}”`).join(', ')
}

export const id = (name) => ({ id: name })
export const button = (label) => ({ label, role: 'button' })
export const title = (label) => ({ id: 'title', label })
export const field = (label) => ({ label, role: 'field' })
export const words = (text) => ({ says: text, role: 'text' })
export const row = (label) => ({ idStart: 'row ', label })
export const says = (text) => ({ says: text })
export const note = (text) => ({ idStart: 'note', says: text })
export const found = (label) => ({ idStart: 'found ', label })
export const KEYBOARD = { role: 'keyboard' }
