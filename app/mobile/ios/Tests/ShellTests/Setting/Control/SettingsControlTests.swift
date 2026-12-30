import XCTest

@testable import Crowbar

final class SettingsControlTests: XCTestCase {
  private struct Case {
    let kind: String
    let isWide: Bool
    let opens: String?
  }

  func testEachControlOfTheContractIsReadAndTheKindsAreTheSame() throws {
    for example in try Contract.examples("controls") {
      XCTAssertNoThrow(try JSONDecoder().decode(SettingsControl.self, from: example))
    }
    XCTAssertEqual(SettingsControl.variants.kinds, try Contract.kinds("controls"))
  }

  func testAControlSaysWhetherItNeedsTheWholeRowAndWhatItOpens() throws {
    let cases = [
      Case(kind: "switch", isWide: false, opens: nil),
      Case(kind: "segmented", isWide: true, opens: nil),
      Case(kind: "text", isWide: true, opens: nil),
      Case(kind: "texts", isWide: true, opens: nil),
      Case(kind: "open", isWide: false, opens: "terminal"),
    ]
    for item in cases {
      let control: SettingsControl = try Contract.read("controls", item.kind)
      XCTAssertEqual(control.isWide, item.isWide, item.kind)
      XCTAssertEqual(control.opens, item.opens, item.kind)
    }
  }
}
