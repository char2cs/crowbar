import UIKit
import XCTest

@testable import Crowbar

final class RunningRowViewTests: XCTestCase {
  private struct Letters {
    let text: RunningText
    let size: CGFloat
    let lines: Int
  }

  @MainActor
  func testItSaysTheNameAndTheSecondLineAndSpinsOnlyWhileTheThreadWorks() throws {
    let content: RunningContent = try Contract.read("requests", "running")
    let cases = [
      (content.rows[0], "Waiting for you 3", nil as String?),
      (content.rows[1], "tide-work +7 −6 3", "syncing"),
    ]
    for (row, detail, dots) in cases {
      let view = RunningRowView(frame: .zero)
      view.frame = CGRect(x: 0, y: 0, width: 380, height: 52)
      view.show(row, in: RunningStyle(colors: nil, text: .usual), symbols: SymbolShelf(.main))
      view.layoutIfNeeded()
      XCTAssertEqual(view.name.text, row.name.text)
      XCTAssertEqual(view.detail.text, detail)
      XCTAssertEqual(view.spinner.isHidden, dots == nil)
      XCTAssertEqual(view.spinner.pattern, dots)
      XCTAssertEqual(view.accessibilityValue, row.words)
      XCTAssertNotNil(view.tile)
      XCTAssertGreaterThan(view.name.frame.width, 0)
    }
  }

  @MainActor
  func testItsLettersAreTheTreesAndTakeASecondLineAtAccessibilitySizes() throws {
    let content: RunningContent = try Contract.read("requests", "running")
    let cases = [
      Letters(text: .usual, size: 17, lines: 1),
      Letters(text: .huge, size: 51, lines: 2),
    ]
    for item in cases {
      let view = RunningRowView(frame: .zero)
      view.frame = CGRect(x: 0, y: 0, width: 380, height: 300)
      let style = RunningStyle(colors: nil, text: item.text)
      view.show(content.rows[0], in: style, symbols: SymbolShelf(.main))
      view.layoutIfNeeded()
      let font = view.name.attributedText?.attribute(.font, at: 0, effectiveRange: nil)
      XCTAssertEqual((font as? UIFont)?.pointSize, item.size)
      XCTAssertEqual(view.name.numberOfLines, item.lines)
      XCTAssertEqual(view.spinner.bounds.width, CGFloat(item.text.spinner))
      XCTAssertTrue(view.spinner.isHidden)
    }
  }

  @MainActor
  func testALongNameMakesTheRowTallerAtAccessibilitySizes() {
    let long = RunningRow(
      id: "row home long",
      tile: nil,
      name: RunningPart(
        text: "Open the gate of the old lighthouse by the harbour",
        tone: .neutral,
        face: .text
      ),
      detail: [],
      badges: [],
      dots: nil,
      words: nil
    )
    XCTAssertEqual(RunningRowView.height(of: long, across: 380, in: .usual), 52)
    XCTAssertGreaterThan(RunningRowView.height(of: long, across: 380, in: .huge), 156)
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
