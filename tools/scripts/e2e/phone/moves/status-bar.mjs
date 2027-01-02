const ACROSS = 0.2
const FROM_THE_TOP = 20
const A_TAP = 0.06

export async function tapTheStatusBar(phone) {
  const { area } = await phone.list()
  const point = { x: area.x + area.width * ACROSS, y: area.y + FROM_THE_TOP, lies: A_TAP }
  await phone.move([{ speed: 1, points: [point] }])
}
