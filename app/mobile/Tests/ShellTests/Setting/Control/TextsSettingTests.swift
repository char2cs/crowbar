import XCTest

@testable import Crowbar

final class TextsSettingTests: XCTestCase {
  private struct Case {
    let text: String
    let place: Int
    let texts: [String]
  }

  func testATextIsChangedAddedOrTakenAway() {
    let setting = TextsSetting(id: "one", label: "One", texts: ["src", "docs"], placeholder: nil)
    let cases = [
      Case(text: "lib", place: 0, texts: ["lib", "docs"]),
      Case(text: "", place: 0, texts: ["docs"]),
      Case(text: "lib", place: 2, texts: ["src", "docs", "lib"]),
      Case(text: "", place: 2, texts: ["src", "docs"]),
    ]
    for item in cases {
      let message = setting.write(item.text, at: item.place)
      XCTAssertEqual(message, .set(id: "one", value: .texts(item.texts)))
    }
  }
}
