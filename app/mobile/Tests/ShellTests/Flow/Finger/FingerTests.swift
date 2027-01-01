import XCTest

final class FingerTests: XCTestCase {
  private static let exact = 0.0001

  private func finger(_ points: [FingerPoint]) -> Finger {
    Finger(starts: 1, speed: 100, points: points)
  }

  func testAFingerRestsAndMovesAtItsSpeed() throws {
    let start = FingerPoint(across: 0, down: 0)
    let held = FingerPoint(across: 0, down: 0, rests: 0.5)
    let end = FingerPoint(across: 30, down: 40)
    let rested = FingerPoint(across: 30, down: 40, rests: 0.2)
    let cases: [(points: [FingerPoint], ends: Double)] = [
      ([start], 1), ([held], 1.5), ([start, end], 1.5), ([held, rested], 2.2),
      ([start, end, start], 2),
    ]
    for (points, ends) in cases {
      let steps = try finger(points).steps()
      XCTAssertEqual(steps.first?.time, 1)
      XCTAssertEqual(steps.last?.time ?? 0, ends, accuracy: Self.exact)
      XCTAssertEqual(steps.last?.down, points.last?.down)
    }
  }

  func testAWayIsMadeOfStepsThatKeepTheirPace() throws {
    let cases: [(length: Double, moves: Int)] = [(5, 1), (19, 1), (53, 5), (100, 10), (900, 90)]
    for (length, moves) in cases {
      let points = [FingerPoint(across: 0, down: 0), FingerPoint(across: length, down: 0)]
      let steps = try finger(points).steps()
      XCTAssertEqual(steps.count - 1, moves, "\(length) points")
      assertEven(steps, apart: length / 100 / Double(moves))
    }
  }

  private func assertEven(
    _ steps: [FingerStep],
    apart seconds: Double
  ) {
    for (before, after) in zip(steps, steps.dropFirst()) {
      XCTAssertEqual(after.time - before.time, seconds, accuracy: Self.exact)
      XCTAssertLessThan(before.across, after.across)
    }
  }

  func testARestingFingerIsHeardAllTheTime() throws {
    let steps = try finger([FingerPoint(across: 5, down: 7, rests: 0.5)]).steps()
    XCTAssertEqual(steps.map { ($0.time * 100).rounded() }, [100, 110, 120, 130, 140, 150])
    for (before, after) in zip(steps, steps.dropFirst().dropLast()) {
      XCTAssertNotEqual(before.across, after.across)
    }
    XCTAssertEqual(steps.last?.across, 5)
    for step in steps { XCTAssertEqual(step.across, 5, accuracy: 1) }
  }

  func testALyingFingerIsSilentUntilItMovesOn() throws {
    let held = FingerPoint(across: 5, down: 7, lies: 0.9)
    let steps = try finger([held, FingerPoint(across: 6, down: 7, lies: 0.3)]).steps()
    let times = steps.map { ($0.time * 100).rounded() }
    XCTAssertEqual(times, [100, 190, 191, 221])
    XCTAssertEqual(steps.map(\.across), [5, 5, 6, 6])
  }

  func testAFingerThatCanNotBeFollowedIsRefused() {
    let point = FingerPoint(across: 0, down: 0)
    let cases = [
      Finger(starts: nil, speed: 100, points: []),
      Finger(starts: nil, speed: 0, points: [point]),
      Finger(starts: nil, speed: 1201, points: [point]),
    ]
    for finger in cases { XCTAssertThrowsError(try finger.steps()) }
  }
}
