import UIKit
import XCTest

@testable import Crowbar

final class MenuAnchorTests: XCTestCase {
  @MainActor
  func testTheAnchorGoesWithItsMenu() throws {
    let host = UIView()
    var gone = 0
    let anchor = MenuAnchor(frame: .zero) { gone += 1 }
    host.addSubview(anchor)
    XCTAssertTrue(anchor.showsMenuAsPrimaryAction)
    anchor.contextMenuInteraction(
      UIContextMenuInteraction(delegate: anchor),
      willEndFor: UIContextMenuConfiguration(identifier: nil),
      animator: nil
    )
    XCTAssertEqual(gone, 1)
    XCTAssertNil(anchor.superview)
  }
}
