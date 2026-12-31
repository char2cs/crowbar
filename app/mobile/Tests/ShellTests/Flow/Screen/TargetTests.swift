import XCTest

final class TargetTests: XCTestCase {
  func testEveryWordOfATargetHasToFit() {
    let part = SeenPart(
      id: "row one two",
      label: "Fix the login, 3 changes",
      role: "button",
      value: "Working",
      states: ["selected"],
      area: Area(left: 0, top: 0, width: 1, height: 1)
    )
    let cases: [(target: Target, fits: Bool)] = [
      (Target(), true),
      (Target(id: "row one two"), true),
      (Target(id: "row one"), false),
      (Target(idStart: "row one"), true),
      (Target(label: "Fix the login"), false),
      (Target(says: "Fix the login"), true),
      (Target(says: "Fix", role: "text"), false),
      (Target(role: "button", value: "Working", state: "selected"), true),
      (Target(value: "Asks"), false),
      (Target(state: "disabled"), false),
    ]
    for (target, fits) in cases { XCTAssertEqual(target.fits(part), fits, target.name) }
  }

  func testATargetIsNamedByWhatItAsksFor() {
    let target = Target(label: "Back", role: "button")
    XCTAssertEqual(target.name, "The part with label “Back”, role “button”")
  }
}
