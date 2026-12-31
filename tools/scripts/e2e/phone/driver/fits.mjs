const RULES = {
  id: (part, id) => part.id === id,
  idStart: (part, start) => part.id.startsWith(start),
  label: (part, label) => part.label === label,
  says: (part, text) => part.label.includes(text),
  role: (part, role) => part.role === role,
  value: (part, value) => part.value === value,
  state: (part, state) => part.states.includes(state),
}

export const fits = (target, part) =>
  Object.entries(target).every(([key, want]) => RULES[key](part, want))
