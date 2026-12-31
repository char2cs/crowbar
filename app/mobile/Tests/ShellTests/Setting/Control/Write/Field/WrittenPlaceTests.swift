import XCTest

@testable import Crowbar

final class WrittenPlaceTests: XCTestCase {
  private struct Case {
    let place: WrittenPlace
    let text: String
    let isNew: Bool
    let value: SettingValue
  }

  func testAPlaceKnowsItsTextAndWhatToSay() {
    let one = TextSetting(id: "one", label: "One", text: "main", placeholder: nil)
    let many = TextsSetting(id: "one", label: "One", texts: ["src"], placeholder: nil)
    let cases = [
      Case(place: .text(one), text: "main", isNew: false, value: .text("lib")),
      Case(place: .texts(many, place: 0), text: "src", isNew: false, value: .texts(["lib"])),
      Case(place: .texts(many, place: 1), text: "", isNew: true, value: .texts(["src", "lib"])),
    ]
    for item in cases {
      XCTAssertEqual(item.place.text, item.text)
      XCTAssertEqual(item.place.isNew, item.isNew)
      XCTAssertEqual(item.place.write("lib"), .set(id: "one", value: item.value))
    }
  }
}
