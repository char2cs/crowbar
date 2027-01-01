import UIKit
import XCTest

@testable import Crowbar

final class RowElementTests: XCTestCase {
  @MainActor
  func testAnElementAsksRustForTheMenuOfTheRowItIs() throws {
    let rust = Rust(answering: try Contract.example("requests", "row"))
    let stage = Stage.lit()
    let element = RowElement(
      in: stage.view,
      over: stage.view,
      wire: Wire(ask: rust.ask, say: rust.say)
    )
    element.accessibilityFrameInContainerSpace = CGRect(x: 100, y: 200, width: 200, height: 40)
    for (id, has) in [("thread-1", true), ("inside thread-1", false)] {
      element.accessibilityIdentifier = id
      XCTAssertEqual(element.accessibilityCustomActions != nil, has, id)
    }
    let place = Spot(CGPoint(x: 200, y: 220))
    XCTAssertEqual(rust.told, [.findRow(place: place), .findRow(place: place)])
  }
}
