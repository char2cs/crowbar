function createFlights() {
  const open = new Map<Promise<unknown>, string>()
  const has = (requestId: string) => [...open.values()].includes(requestId)
  function during<T>(requestId: string, request: () => Promise<T>): Promise<T> {
    const flight = request()
    open.set(flight, requestId)
    return flight.finally(() => open.delete(flight))
  }
  return { has, during }
}

export const flights = createFlights()
