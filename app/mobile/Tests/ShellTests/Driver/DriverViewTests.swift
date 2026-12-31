import UIKit
import XCTest

@testable import Crowbar

final class DriverViewTests: XCTestCase {
  @MainActor
  func testRustIsAskedForTheElementsAndTheDriverSeesTheRestToo() throws {
    let rust = Rust(answering: try Contract.example("requests", "elements"))
    let view = DriverView(over: UIView(), answers: Answers(ask: rust.ask))
    let read = view.accessibilityElements as? [UIAccessibilityElement]
    let driven = view.automationElements as? [UIAccessibilityElement]
    XCTAssertEqual(rust.told, [.findElements, .findElements])
    XCTAssertEqual(read?.map(\.accessibilityIdentifier), ["thread-1"])
    XCTAssertEqual(driven?.map(\.accessibilityIdentifier), ["thread-1", "crowbar.rest"])
    XCTAssertEqual(driven?.last?.accessibilityValue, "7")
    XCTAssertIdentical(read?.first, driven?.first)
  }
}
