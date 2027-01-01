struct Finger: Decodable, Equatable {
  private static let stepLasts = 0.1
  private static let fastest = 1200.0
  private static let tremble = 0.34
  private static let sides = 2
  private static let aHair = 0.001

  var starts: Double?
  let speed: Double
  let points: [FingerPoint]

  func steps() throws -> [FingerStep] {
    guard speed > 0, let first = points.first else {
      throw Problem(what: "A finger needs a speed and a point where it comes down")
    }
    guard speed <= Self.fastest else {
      throw Problem(what: "The simulator loses points of a finger faster than \(Self.fastest)")
    }
    let start = FingerStep(across: first.across, down: first.down, time: starts ?? 0)
    let down = stay(at: first, after: [start])
    return points.dropFirst()
      .reduce(into: down) { steps, point in
        steps = stay(at: point, after: steps + way(from: steps.last ?? start, to: point))
      }
  }

  private static func steps(in seconds: Double) -> Double {
    max(1, (seconds / stepLasts + aHair).rounded(.down))
  }

  private func way(
    from last: FingerStep,
    to point: FingerPoint
  ) -> [FingerStep] {
    let (across, down) = (point.across - last.across, point.down - last.down)
    let seconds = (across * across + down * down).squareRoot() / speed
    let count = Self.steps(in: seconds)
    return (1...Int(count))
      .map { step in
        let share = Double(step) / count
        return FingerStep(
          across: last.across + across * share,
          down: last.down + down * share,
          time: last.time + seconds * share
        )
      }
  }

  private func stay(
    at point: FingerPoint,
    after steps: [FingerStep]
  ) -> [FingerStep] {
    let time = steps.last?.time ?? 0
    guard let lies = point.lies, lies > 0 else { return steps + rest(at: point, since: time) }
    let still = FingerStep(across: point.across, down: point.down, time: time + lies)
    return steps + [still] + rest(at: point, since: still.time)
  }

  private func rest(
    at point: FingerPoint,
    since time: Double
  ) -> [FingerStep] {
    guard let rests = point.rests, rests > 0 else { return [] }
    let count = Int(Self.steps(in: rests))
    return (1...count)
      .map { step in
        let isAside = step < count && !step.isMultiple(of: Self.sides)
        return FingerStep(
          across: point.across + (isAside ? Self.tremble : 0),
          down: point.down,
          time: time + rests * Double(step) / Double(count)
        )
      }
  }
}
