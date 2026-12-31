import UIKit
import XCTest

@testable import Crowbar

final class HeaderViewTests: XCTestCase {
  private static let place = CGPoint(x: 34, y: 90)

  @MainActor
  func testTheGlassStaysWhileOneSymbolTurnsIntoAnother() throws {
    let header = header(on: Stage.lit())
    header.follow([item(id: "hosts", marks: ["SidebarToggle": 1])])
    let first = try XCTUnwrap(header.button("hosts"))
    header.follow([
      item(id: "back-thread", marks: ["SidebarToggle": 0.25, "CaretLeft": 0.75])
    ])
    let second = try XCTUnwrap(header.button("back-thread"))
    XCTAssertIdentical(first, second)
    XCTAssertEqual(second.alpha, 1)
    XCTAssertEqual(second.frame, CGRect(x: 12, y: 68, width: 44, height: 44))
    XCTAssertEqual(second.accessibilityLabel, "Label of back-thread")
    XCTAssertEqual(shares(on: second), [0.25, 0.75])
    header.follow([item(id: "back-thread", marks: ["CaretLeft": 1])])
    XCTAssertEqual(shares(on: second), [1])
  }

  @MainActor
  func testEverySymbolThatRustNamesIsOnTheShelf() {
    let symbols = SymbolShelf(.main)
    let cases = ["CaretLeft", "Code", "FloppyDisk", "SidebarToggle", "SidebarToggleRight", "X"]
    for name in cases {
      XCTAssertNotNil(symbols.drawing(name), name)
    }
  }

  @MainActor
  func testAPressTellsTheIdThatTheButtonHasNow() throws {
    let rust = Rust()
    let stage = Stage.lit()
    let header = HeaderView(over: stage.view, symbols: SymbolShelf(.main), say: rust.say)
    for id in ["hosts", "back"] {
      header.follow([item(id: id)])
      try XCTUnwrap(header.button(id)).sendActions(for: .primaryActionTriggered)
    }
    XCTAssertEqual(rust.told, [.pressHeaderButton(id: "hosts"), .pressHeaderButton(id: "back")])
  }

  @MainActor
  func testOnlyTheButtonsTakeTouches() {
    let header = header(on: Stage.lit())
    XCTAssertNil(header.hitTest(Self.place, with: nil))
    header.follow([item(id: "hosts")])
    XCTAssertIdentical(header.hitTest(Self.place, with: nil), header.button("hosts"))
    XCTAssertNil(header.hitTest(CGPoint(x: 200, y: 90), with: nil))
    header.follow([])
    XCTAssertNil(header.button("hosts"))
    XCTAssertNil(header.hitTest(Self.place, with: nil))
  }

  @MainActor
  private func header(on stage: Stage) -> HeaderView {
    HeaderView(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
  }

  private func item(
    id: String,
    marks: KeyValuePairs<String, Double> = ["CaretLeft": 1]
  ) -> HeaderItem {
    HeaderItem(
      spot: "leading",
      frame: Frame(left: 12, top: 68, width: 44, height: 44),
      id: id,
      label: "Label of \(id)",
      marks: marks.map { HeaderMark(symbol: $0.key, share: $0.value) },
      states: []
    )
  }

  @MainActor
  private func shares(on button: UIButton) -> [Double] {
    button.subviews.compactMap { $0 as? UIImageView }.map { Double($0.alpha) }.sorted()
  }
}
