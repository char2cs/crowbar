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
export const says = (text) => ({ says: text })
export const button = (label) => ({ label, role: 'button' })
export const heading = (label) => ({ label, role: 'heading' })
export const row = (label) => ({ idStart: 'row ', label })
export const working = (label) => ({ idStart: 'working ', label })
export const space = (label) => ({ idStart: 'space ', label })
export const host = (label) => ({ idStart: 'host-', label })
