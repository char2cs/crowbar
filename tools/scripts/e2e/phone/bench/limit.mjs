const USUAL_MINUTES = 5
const MINUTE_MS = 60_000

export async function playWithin({ link, said }, { minutes = USUAL_MINUTES, run }) {
  const late = () => link.lose(`the flow did not end within ${minutes} minutes at: ${said.at(-1)}`)
  const limit = setTimeout(late, minutes * MINUTE_MS)
  const lost = link.lost.then((error) => {
    throw error
  })
  try {
    await Promise.race([run(), lost])
  } finally {
    clearTimeout(limit)
  }
}
