import XCTest

final class PaceTests: XCTestCase {
  func testAPathThatCameBackTooSoonIsRefused() {
    for (lasts, took) in [(9, 2.6), (0.5, 0.1)] {
      XCTAssertThrowsError(try Pace(lasts: lasts).check(took: took), "\(lasts) in \(took)")
    }
    for (lasts, took) in [(9, 9.4), (0.5, 0.5), (0, 0)] {
      XCTAssertNoThrow(try Pace(lasts: lasts).check(took: took), "\(lasts) in \(took)")
    }
  }

  func testAPathLastsAsLongAsItsLastFinger() throws {
    let point = FingerPoint(across: 0, down: 0, rests: 1)
    let fingers = [0.5, 2, 1].map { Finger(starts: $0, speed: 100, points: [point]) }
    XCTAssertEqual(try Pace(of: fingers).lasts, 3)
    XCTAssertEqual(try Pace(of: []).lasts, 0)
  }
}
