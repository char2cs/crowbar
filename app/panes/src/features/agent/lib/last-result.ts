export function lastResult<Arg, Key, Result>(
  keyOf: (arg: Arg) => Key,
  compute: (arg: Arg) => Result,
): (arg: Arg) => Result {
  let last: [Key, Result] | undefined
  return (arg) => {
    const key = keyOf(arg)
    if (!last || last[0] !== key) last = [key, compute(arg)]
    return last[1]
  }
}
