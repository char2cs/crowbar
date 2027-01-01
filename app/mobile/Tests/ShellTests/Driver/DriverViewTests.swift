import UIKit
import XCTest

@testable import Crowbar

final class DriverViewTests: XCTestCase {
  @MainActor
  func testRustIsAskedForTheElementsAndTheDriverSeesTheRestToo() throws {
    let rust = Rust(answering: try Contract.example("requests", "elements"))
    let view = driver(over: UIView(), asking: rust)
    let read = view.accessibilityElements as? [UIAccessibilityElement]
    let driven = view.automationElements as? [UIAccessibilityElement]
    XCTAssertEqual(rust.told, [.findElements, .findElements])
    XCTAssertEqual(read?.map(\.accessibilityIdentifier), ["thread-1"])
    XCTAssertEqual(driven?.map(\.accessibilityIdentifier), ["thread-1", "crowbar.rest"])
    XCTAssertEqual(driven?.last?.accessibilityValue, "7")
    XCTAssertIdentical(read?.first, driven?.first)
  }

  @MainActor
  func testAHeaderButtonIsReadWhereRustListsItAndOnlyThere() throws {
    let rust = Rust(answering: try Contract.example("requests", "elements"))
    let host = UIView()
    let header = HeaderView(over: host, symbols: SymbolShelf(.main), say: rust.say)
    let view = DriverView(over: host, wire: Wire(ask: rust.ask, say: rust.say), header: header)
    let item = HeaderItem(
      spot: "leading",
      frame: Frame(left: 12, top: 68, width: 44, height: 44),
      id: "thread-1",
      label: "Back",
      marks: [],
      states: []
    )
    header.follow([item])
    let read = try XCTUnwrap(view.accessibilityElements)
    XCTAssertEqual(read.count, 1)
    XCTAssertIdentical(read.first as? UIButton, header.button("thread-1"))
    XCTAssertEqual(header.accessibilityElements?.count, 0)
  }

  @MainActor
  func testAnElementOfARowHasTheActionsOfItsMenu() throws {
    let elements = try Contract.example("requests", "elements")
    let row = try Contract.example("requests", "row")
    let rust = Rust(each: { $0 == .findElements ? elements : row })
    let stage = Stage.lit()
    let view = driver(over: stage.view, asking: rust)
    let read = try XCTUnwrap(view.accessibilityElements?.first as? UIAccessibilityElement)
    XCTAssertFalse(try XCTUnwrap(read.accessibilityCustomActions).isEmpty)
  }

  @MainActor
  func testTheEscapeGestureOfVoiceOverLeadsBack() {
    let rust = Rust()
    let host = UIView()
    let header = HeaderView(over: host, symbols: SymbolShelf(.main), say: rust.say)
    let driver = DriverView(over: host, wire: Wire(ask: rust.ask, say: rust.say), header: header)
    let cases: [UIView] = [header, driver]
    for view in cases {
      XCTAssertTrue(view.accessibilityPerformEscape())
    }
    XCTAssertEqual(rust.told, [.escape, .escape])
  }

  @MainActor
  private func driver(
    over host: UIView,
    asking rust: Rust
  ) -> DriverView {
    let header = HeaderView(over: host, symbols: SymbolShelf(.main), say: rust.say)
    return DriverView(over: host, wire: Wire(ask: rust.ask, say: rust.say), header: header)
  }
}
