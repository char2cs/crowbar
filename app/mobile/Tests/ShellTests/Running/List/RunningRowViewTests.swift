import UIKit
import XCTest

@testable import Crowbar

final class RunningRowViewTests: XCTestCase {
  @MainActor
  func testItSaysTheNameAndTheSecondLineAndSpinsOnlyWhileTheThreadWorks() throws {
    let content: RunningContent = try Contract.read("requests", "running")
    let cases = [
      (content.rows[0], "Waiting for you 3", false),
      (content.rows[1], "tide-work +7 −6 3", true),
    ]
    for (row, detail, spins) in cases {
      let view = RunningRowView(strip: DotStrip(in: .main))
      view.frame = CGRect(x: 0, y: 0, width: 380, height: 52)
      view.show(row, colors: nil, symbols: SymbolShelf(.main))
      view.layoutIfNeeded()
      XCTAssertEqual(view.name.text, row.name.text)
      XCTAssertEqual(view.detail.text, detail)
      XCTAssertEqual(view.spinner.isHidden, !spins)
      XCTAssertEqual(view.accessibilityValue, row.words)
      XCTAssertNotNil(view.tile)
      XCTAssertGreaterThan(view.name.frame.width, 0)
    }
  }

  @MainActor
  func testItsColorsAreThoseOfTheLook() throws {
    let look: LookRequest = try Contract.read("requests", "look")
    let colors = look.colors
    let cases: [(RunningPart.Tone, Tint)] = [
      (.neutral, colors.text), (.muted, colors.quiet), (.waiting, colors.waiting),
      (.positive, colors.positive), (.negative, colors.danger), (.accent, colors.accent),
    ]
    for (tone, tint) in cases {
      XCTAssertEqual(RunningRowView.ink(tone, in: colors), tint.ink, "\(tone)")
    }
  }
}
