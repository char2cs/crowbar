import SwiftUI
import XCTest

@testable import Crowbar

final class SheetViewTests: XCTestCase {
  private static let closeEnough: CGFloat = 0.02

  @MainActor
  func testEverySheetWearsTheColourOfItsSpaceAtEachHeight() async throws {
    let look = Look()
    let request: LookRequest = try Contract.read("requests", "look")
    look.follow(request, on: UIWindow())
    let kinds = ["models", "add", "settings", "theme", "places"]
    let cases = kinds.flatMap { kind in OpenSheet.Height.allCases.map { (kind, $0) } }
    for (kind, height) in cases {
      let pose = OpenSheet.Pose(height: height, textSize: .large)
      let sheet = try await OpenSheet.open(
        try Contract.read("sheets", kind),
        wearing: look,
        in: pose
      )
      defer { sheet.close() }
      let picture = try Picture(of: sheet.view)
      assertSame(picture.ground, request.colors.surface, "\(kind), \(pose): \(picture.summary)")
    }
  }

  private func assertSame(
    _ seen: [CGFloat],
    _ worn: Tint,
    _ sheet: String
  ) {
    let wanted = [worn.red, worn.green, worn.blue]
    XCTAssertEqual(seen.count, wanted.count, sheet)
    for (seen, wanted) in zip(seen, wanted) {
      XCTAssertEqual(seen, wanted, accuracy: Self.closeEnough, sheet)
    }
  }
}
