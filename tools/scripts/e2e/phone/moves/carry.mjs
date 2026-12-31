const UNTIL_LIFTED = 0.9
const CARRY_SPEED = 400
export const A_MOMENT = 0.3

export const carrying = (from, ...stops) => ({
  speed: CARRY_SPEED,
  points: [{ ...from, lies: UNTIL_LIFTED }, ...stops],
})

export const carry = (phone, target, place) => phone.carry(target, { ...place, lies: A_MOMENT })
