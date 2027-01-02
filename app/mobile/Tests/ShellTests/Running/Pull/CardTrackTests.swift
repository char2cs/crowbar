import UIKit
import XCTest

@testable import Crowbar

final class CardTrackTests: XCTestCase {
  @MainActor
  func testOneSpringCarriesTheProgressWithThePushOfTheFinger() throws {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let track = CardTrack(frame: CGRect(x: 0, y: 0, width: 1, height: 1))
    stage.view.addSubview(track)
    var seen: [CGFloat] = []
    var arrivals = 0
    track.step = { seen.append($0) }
    let cases: [(CGFloat, CGFloat, CGFloat)] = [(0, 1, 3), (0.6, 0, 1.5)]
    for (start, end, push) in cases {
      track.move(to: start)
      XCTAssertEqual(track.progress, start)
      XCTAssertEqual(seen.last, start)
      track.run(to: end, push: push) { arrivals += 1 }
      XCTAssertTrue(track.isMoving)
      let spring = try XCTUnwrap(
        track.layer.animation(forKey: CardTrackLayer.key) as? CASpringAnimation
      )
      XCTAssertEqual(spring.initialVelocity, push)
      track.finish()
      XCTAssertFalse(track.isMoving)
      XCTAssertEqual(seen.last, end)
    }
    XCTAssertEqual(arrivals, 2)
  }

  @MainActor
  func testWhatTheFingerPutsThereIsTheOneProgressThereIs() {
    let track = CardTrack(frame: CGRect(x: 0, y: 0, width: 1, height: 1))
    let cases: [CGFloat] = [0.3, 0.8, 0]
    for progress in cases {
      track.move(to: progress)
      XCTAssertEqual(track.progress, progress)
      XCTAssertEqual((track.layer as? CardTrackLayer)?.progress, progress)
    }
  }

  @MainActor
  func testOutOfSightItArrivesAtOnceAndStoppedItNeverDoes() {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let cases: [(Bool, Int)] = [(false, 1), (true, 0)]
    for (isShown, arrivals) in cases {
      let track = CardTrack(frame: CGRect(x: 0, y: 0, width: 1, height: 1))
      if isShown { stage.view.addSubview(track) }
      var arrived = 0
      track.run(to: 1, push: 0) { arrived += 1 }
      track.stop()
      XCTAssertEqual(arrived, arrivals, "\(isShown)")
    }
  }
}
