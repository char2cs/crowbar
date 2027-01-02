import UIKit
import XCTest

@testable import Crowbar

final class CardPaperTests: XCTestCase {
  @MainActor
  func testItDrawsThePictureWithoutItsBorderAndTilesTheTextureOverIt() throws {
    let ground: RunningGround = try Contract.read("requests", "runningGround")
    let paper = CardPaper(frame: CGRect(x: 0, y: 0, width: 402, height: 874))
    paper.show(ground.below)
    paper.layoutIfNeeded()
    XCTAssertNotNil(paper.wash.layer.contents)
    XCTAssertEqual(paper.wash.frame, paper.bounds)
    XCTAssertEqual(paper.grain.frame, paper.bounds)
    XCTAssertNotNil(paper.grain.backgroundColor)
    paper.weigh(fill: 0.5, grain: 0.5)
    XCTAssertEqual(paper.wash.alpha, 0.5, accuracy: 0.001)
    XCTAssertEqual(paper.grain.alpha, 0.25, accuracy: 0.001)
    paper.show(nil)
    XCTAssertNil(paper.wash.layer.contents)
    XCTAssertNil(paper.grain.backgroundColor)
  }

  @MainActor
  func testThePictureIsWrappedInATexelThatIsNotDrawn() {
    let inner = CardPaper.inner(of: CGSize(width: 258, height: 560))
    XCTAssertEqual(inner.minX, 1 / 258, accuracy: 0.0001)
    XCTAssertEqual(inner.width, 256 / 258, accuracy: 0.0001)
    XCTAssertEqual(inner.height, 558 / 560, accuracy: 0.0001)
  }
}
