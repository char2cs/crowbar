import UIKit
import XCTest

@testable import Crowbar

final class CameraViewTests: XCTestCase {
  private struct Case {
    let rect: CGRect
    let side: CGFloat
    let corner: Double
  }

  @MainActor
  func testItStandsWhereRustSaysAndLetsTouchesThrough() {
    let view = CameraView(in: UIView())
    XCTAssertTrue(view.isHidden)
    XCTAssertFalse(view.isUserInteractionEnabled)
    let cases = [
      Case(rect: CGRect(x: 16, y: 116, width: 370, height: 404), side: 236, corner: 44),
      Case(rect: CGRect(x: 28, y: 700, width: 346, height: 80), side: 48, corner: 40),
    ]
    for item in cases {
      let (rect, size) = (item.rect, CGSize(width: item.side, height: item.side))
      let target = CGRect(origin: CGPoint(x: rect.minX + 60, y: rect.minY + 16), size: size)
      let ink = Tint(red: 1, green: 1, blue: 1, alpha: 1)
      view.follow(
        CameraRequest(frame: frame(rect), target: frame(target), corner: item.corner, ink: ink)
      )
      XCTAssertEqual(view.frame, rect)
      XCTAssertEqual(view.layer.cornerRadius, item.corner)
      XCTAssertEqual(view.preview.picture.frame, CGRect(origin: .zero, size: rect.size))
      let marked = view.marks.shape.path?.boundingBoxOfPath ?? .null
      XCTAssertEqual(marked.minX, 61.75, accuracy: 0.01)
      XCTAssertEqual(marked.maxY, 16 + size.height - 1.75, accuracy: 0.01)
    }
    view.appear()
    XCTAssertFalse(view.isHidden)
    view.disappear()
    XCTAssertTrue(view.isHidden)
  }

  private func frame(_ rect: CGRect) -> Frame {
    Frame(left: rect.minX, top: rect.minY, width: rect.width, height: rect.height)
  }
}
