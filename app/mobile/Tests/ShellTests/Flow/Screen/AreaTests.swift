import XCTest

final class AreaTests: XCTestCase {
  func testTheMiddleIsWhereAFingerGoes() {
    let middle = Area(left: 12, top: 60, width: 44, height: 40).middle
    XCTAssertEqual(middle.across, 34)
    XCTAssertEqual(middle.down, 80)
  }

  func testAnAreaShowsWhatReachesIntoIt() {
    let phone = Area(left: 0, top: 0, width: 402, height: 874)
    let cases: [(part: Area, isShown: Bool)] = [
      (Area(left: 12, top: 60, width: 44, height: 44), true),
      (Area(left: 390, top: 60, width: 44, height: 44), true),
      (Area(left: 402, top: 60, width: 44, height: 44), false),
      (Area(left: -44, top: 60, width: 44, height: 44), false),
      (Area(left: 12, top: 900, width: 44, height: 44), false),
      (Area(left: 12, top: 60, width: 0, height: 44), false),
    ]
    for (part, isShown) in cases { XCTAssertEqual(phone.shows(part), isShown, "\(part)") }
  }
}
