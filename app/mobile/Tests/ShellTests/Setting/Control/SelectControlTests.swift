import SwiftUI
import XCTest

@testable import Crowbar

final class SelectControlTests: XCTestCase {
  @MainActor
  func testALongChoiceGoesOnBelowItselfOnceTheTextIsLarge() {
    let cases: [(DynamicTypeSize, Bool)] = [
      (.large, false), (.xxxLarge, false), (.accessibility1, true), (.accessibility5, true),
    ]
    for (size, isHigher) in cases {
      let sized = Sized(textSize: size)
      let short = sized.height(control("Mac"))
      let long = sized.height(control("The computer under the desk in the studio"))
      XCTAssertEqual(long > short + 1, isHigher, "\(size) \(short) \(long)")
    }
  }

  @MainActor
  private func control(_ name: String) -> SelectControl {
    let computers = ChoiceSetting(
      id: "computer",
      label: "Computer",
      choices: [Choice(id: "one", title: name, detail: nil, icon: nil)],
      chosen: "one"
    )
    return SelectControl(setting: computers) { _ in }
  }
}
