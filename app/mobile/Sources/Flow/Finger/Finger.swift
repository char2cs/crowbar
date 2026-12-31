struct Finger: Decodable, Equatable {
  private static let stepsInASecond = 60.0
  private static let fastest = 1200.0
  private static let tremble = 0.34
  private static let sides = 2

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
    let down = [start] + rest(at: first, since: start.time)
    return points.dropFirst()
      .reduce(into: down) { steps, point in
        steps += way(from: steps.last ?? start, to: point)
        steps += rest(at: point, since: (steps.last ?? start).time)
      }
  }

  private func way(
    from last: FingerStep,
    to point: FingerPoint
  ) -> [FingerStep] {
    let (across, down) = (point.across - last.across, point.down - last.down)
    let seconds = (across * across + down * down).squareRoot() / speed
    let count = max(1, (seconds * Self.stepsInASecond).rounded(.up))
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

  private func rest(
    at point: FingerPoint,
    since time: Double
  ) -> [FingerStep] {
    guard let rests = point.rests, rests > 0 else { return [] }
    let count = Int((rests * Self.stepsInASecond).rounded(.up))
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
