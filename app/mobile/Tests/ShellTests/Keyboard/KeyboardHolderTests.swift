import UIKit
import WebKit
import XCTest

@testable import Crowbar

final class KeyboardHolderTests: XCTestCase {
  private final class Field: UIView {
    override var isFirstResponder: Bool { true }
  }

  func testTheHoldersAreThoseOfTheContract() throws {
    let names = Set(KeyboardHolder.allCases.map(\.rawValue))
    XCTAssertEqual(names, try Contract.names("keyboardHolders"))
  }

  @MainActor
  func testTheKeyboardBelongsToTheViewThatTypes() {
    let cases: [(UIView?, KeyboardHolder)] = [
      (Field(), .gpui),
      (web(holding: Field()), .web),
      (nil, .sheet),
    ]
    for (view, holder) in cases {
      let host = UIView()
      if let view { host.addSubview(view) }
      XCTAssertEqual(KeyboardHolder(under: host), holder)
    }
  }

  @MainActor
  private func web(holding field: UIView) -> UIView {
    let web = WKWebView()
    web.addSubview(field)
    return web
  }
}
