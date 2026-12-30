import XCTest

final class ScreenTests: XCTestCase {
  private static let there = Area(left: 12, top: 60, width: 44, height: 44)
  private static let below = Area(left: 12, top: 900, width: 44, height: 44)

  private let screen = Screen(
    area: Area(left: 0, top: 0, width: 402, height: 874),
    parts: [
      SeenPart(id: "a", label: "Back", role: "button", area: below),
      SeenPart(id: "b", label: "Back", role: "button", area: there),
      SeenPart(id: "c", label: "Back", role: "button", area: there),
    ]
  )

  func testTheFirstPartThatCanBeSeenIsChosen() throws {
    let cases: [(target: Target, want: String?)] = [
      (Target(label: "Back"), "b"),
      (Target(label: "Back", place: 1), "c"),
      (Target(label: "Back", place: 2), nil),
      (Target(id: "a"), nil),
      (Target(label: "Forward"), nil),
    ]
    for (target, want) in cases {
      XCTAssertEqual(try? screen.part(target).id, want, target.name)
      XCTAssertEqual(screen.fulfils(.there, of: target), want != nil)
      XCTAssertEqual(screen.fulfils(.gone, of: target), want == nil)
    }
  }
}
