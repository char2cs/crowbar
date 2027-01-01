import SwiftUI
import XCTest

@testable import Crowbar

final class PartButtonTests: XCTestCase {
  @MainActor
  func testOnlyLargeWordsGoOnToTheNextLine() {
    let cases: [(DynamicTypeSize, Bool)] = [
      (.large, false), (.xxxLarge, false), (.accessibility4, true), (.accessibility5, true),
    ]
    for (size, goesOn) in cases {
      let sized = Sized(textSize: size)
      let long = sized.height(button("Revoke the phone in the living room"))
      XCTAssertEqual(long > sized.height(button("Add")), goesOn, "\(size) \(long)")
    }
  }

  @MainActor
  private func button(_ title: String) -> PartButton {
    PartButton(button: ActionButton(id: "one", title: title, role: .plain, enabled: true)) {}
  }
}
