import XCTest

@testable import Crowbar

final class DotGridTests: XCTestCase {
  private struct Case {
    let point: CGPoint
    let dots: [ThemeDot]
    let dot: Int?
  }

  private static let field = CGSize(width: 252, height: 152)

  private let grid = DotGrid(size: field)

  func testAPointIsASpotInsideTheField() {
    let cases: [(CGPoint, CGPoint)] = [
      (CGPoint(x: 76, y: 76), CGPoint(x: 0.25, y: 0.5)),
      (CGPoint(x: -5, y: 500), CGPoint(x: 0, y: 1)),
    ]
    for (point, share) in cases {
      XCTAssertEqual(grid.spot(point), Spot(share))
    }
    XCTAssertEqual(grid.point(Spot(CGPoint(x: 0.25, y: 0.5))), CGPoint(x: 76, y: 76))
    XCTAssertEqual(DotGrid(size: .zero).spot(CGPoint(x: 5, y: 5)), Spot(.zero))
  }

  func testADotAtTheEdgeIsWholeWithItsShadow() {
    let room = CGRect(origin: .zero, size: Self.field)
    let ends: [CGFloat] = [0, 1]
    let corners = ends.flatMap { across in ends.map { CGPoint(x: across, y: $0) } }
    for corner in corners {
      let middle = grid.point(Spot(corner))
      let dot = CGRect(origin: middle, size: .zero).insetBy(dx: -DotMark.reach, dy: -DotMark.reach)
      XCTAssertTrue(room.contains(dot), "\(corner)")
      XCTAssertEqual(grid.spot(middle), Spot(corner))
    }
  }

  func testAFingerTakesTheDotUnderItOrTheFirst() {
    let ink = Tint(red: 0, green: 0, blue: 0, alpha: 1)
    let dots = [CGPoint(x: 0.25, y: 0.5), CGPoint(x: 0.75, y: 0.5)]
      .map { ThemeDot(place: Spot($0), color: ink) }
    let cases = [
      Case(point: CGPoint(x: 81, y: 76), dots: dots, dot: 0),
      Case(point: CGPoint(x: 171, y: 86), dots: dots, dot: 1),
      Case(point: CGPoint(x: 126, y: 26), dots: dots, dot: 0),
      Case(point: CGPoint(x: 81, y: 76), dots: [], dot: nil),
    ]
    for item in cases {
      XCTAssertEqual(grid.dot(at: item.point, among: item.dots), item.dot)
    }
  }
}
