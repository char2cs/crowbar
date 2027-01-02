import XCTest

@testable import Crowbar

final class ChoiceSettingTests: XCTestCase {
  func testOnlyAnotherChoiceIsTold() {
    let setting = setting(["ask", "free"], chosen: "ask")
    let cases: [(String?, Message?)] = [
      ("free", .set(id: "one", value: .choice("free"))), ("ask", nil), (nil, nil),
    ]
    for (choice, message) in cases {
      XCTAssertEqual(setting.choose(choice), message)
    }
    XCTAssertEqual(setting.title, "ASK")
  }

  private func setting(
    _ choices: [String],
    chosen: String?
  ) -> ChoiceSetting {
    ChoiceSetting(
      id: "one",
      label: "One",
      choices: choices.map { Choice(id: $0, title: $0.uppercased(), detail: nil, icon: nil) },
      chosen: chosen
    )
  }
}
