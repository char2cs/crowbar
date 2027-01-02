import UIKit
import XCTest

@testable import Crowbar

final class CardOrderTests: XCTestCase {
  @MainActor
  func testRaisedItLiesOverTheHeaderAndUnderWhatSpeaksAndLoweredItStandsAsBefore() {
    let (host, card, header, notes) = (UIView(), UIView(), UIView(), UIView())
    for view in [card, header, notes] { host.addSubview(view) }
    header.layer.zPosition = 1
    notes.layer.zPosition = 1
    let order = CardOrder(header: header)
    order.raise(card)
    XCTAssertEqual(host.subviews, [header, card, notes])
    XCTAssertEqual(card.layer.zPosition, 1)
    order.lower(card, after: nil)
    XCTAssertEqual(host.subviews, [card, header, notes])
    XCTAssertEqual(card.layer.zPosition, 0)
    CardOrder(header: nil).raise(card)
    XCTAssertEqual(card.layer.zPosition, 0)
  }
}
