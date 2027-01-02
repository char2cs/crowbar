import SwiftUI
import XCTest

@testable import Crowbar

final class WavePathTests: XCTestCase {
  func testTheWaveRunsAcrossAndIsNeverFlat() {
    let rect = CGRect(x: 0, y: 0, width: 240, height: 64)
    let cases: [(Double, CGFloat)] = [(0, 16), (0.5, 25), (1, 34)]
    for (share, height) in cases {
      let path = WavePath(share: share).path(in: rect)
      XCTAssertEqual(path.currentPoint, CGPoint(x: 240, y: 32))
      XCTAssertEqual(path.boundingRect.height, height, accuracy: 0.1)
    }
    var wave = WavePath(share: 0)
    wave.animatableData = 1
    XCTAssertEqual(wave.share, 1)
  }
}
