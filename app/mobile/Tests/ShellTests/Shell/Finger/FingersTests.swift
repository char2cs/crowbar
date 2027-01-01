import UIKit
import XCTest

@testable import Crowbar

final class FingersTests: XCTestCase {
  private struct Case {
    let moved: CGPoint
    let speed: CGPoint
  }

  private struct Travel {
    let before: CGFloat
    let during: CGFloat
  }

  private final class Landing: UITouch {
    private let place: CGPoint
    private let touched: UIView?

    override var view: UIView? { touched }

    init(
      at place: CGPoint,
      on touched: UIView? = nil
    ) {
      self.place = place
      self.touched = touched
      super.init()
    }

    override func location(in view: UIView?) -> CGPoint { place }
  }

  @MainActor
  func testRustHearsWhereTheFingerLandedAndWhereItGoes() {
    let cases = [
      Case(moved: .zero, speed: .zero),
      Case(moved: .zero, speed: CGPoint(x: 900, y: 90)),
      Case(moved: CGPoint(x: 4, y: 1), speed: CGPoint(x: 900, y: 90)),
    ]
    for item in cases {
      let (host, rust) = (UIView(), Rust())
      let landed = CGPoint(x: 2, y: 400)
      let pan = SlideTests.HeldPan(
        .possible,
        at: CGPoint(x: 12, y: 401),
        moved: item.moved,
        speed: item.speed
      )
      let fingers = Fingers(on: host, pan: pan, answers: Answers(ask: rust.ask), tell: rust.say)
      XCTAssertTrue(fingers.gestureRecognizer(pan, shouldReceive: Landing(at: landed)))
      pan.touches = 1
      _ = fingers.gestureRecognizer(pan, shouldReceive: Landing(at: CGPoint(x: 300, y: 9)))
      _ = fingers.gestureRecognizerShouldBegin(pan)
      let touch = FingerTouch(at: landed, movement: CGPoint(x: 10, y: 1), in: host)
      XCTAssertEqual(rust.told, [.findSwipe(touch)])
    }
  }

  @MainActor
  func testAFingerOnANoteBelongsToTheNote() {
    let host = UIView()
    let fingers = Fingers(on: host, answers: Answers(ask: { _ in Data() }), tell: { _ in })
    let note = NoteView(strip: nil, say: { _ in })
    host.addSubview(note)
    for (touched, isHeard) in [(host, true), (note, false), (note.words, false)] {
      let touch = Landing(at: .zero, on: touched)
      XCTAssertEqual(fingers.gestureRecognizer(fingers.pan, shouldReceive: touch), isHeard)
    }
  }

  @MainActor
  func testASlideContainsWhatTheFingerCoveredBeforeItBegan() {
    let (host, rust, pan) = (UIView(), Rust(), SlideTests.HeldPan(.possible))
    let fingers = Fingers(on: host, pan: pan, answers: Answers(ask: rust.ask), tell: rust.say)
    let slides = [
      Travel(before: 309, during: 0), Travel(before: 0, during: 60), Travel(before: 3, during: 40),
    ]
    for slide in slides { move(pan, slide, over: fingers) }
    let wanted = [309, 309, 0, 60, 3, 43].map { Spot(CGPoint(x: $0, y: 0)) }
    XCTAssertEqual(rust.told.compactMap(\.travelled), wanted)
    XCTAssertIdentical(pan.view, host)
  }

  @MainActor
  private func move(
    _ pan: SlideTests.HeldPan,
    _ slide: Travel,
    over fingers: Fingers
  ) {
    pan.moved = CGPoint(x: slide.before, y: 0)
    _ = fingers.gestureRecognizerShouldBegin(pan)
    for (state, moved) in [(UIGestureRecognizer.State.began, 0), (.ended, slide.during)] {
      (pan.held, pan.moved) = (state, CGPoint(x: moved, y: 0))
      fingers.slide()
    }
  }

  @MainActor
  func testAPanBeginsOnlyWhenRustSaysSo() {
    for (answer, begins) in [
      (#"{"kind":"swipe","begins":true}"#, true),
      (#"{"kind":"swipe","begins":false}"#, false),
      ("", false),
    ] {
      let host = UIView()
      let touch = FingerTouch(at: .zero, movement: .zero, in: host)
      let fingers = Fingers(
        on: host,
        answers: Answers(ask: { $0 == .findSwipe(touch) ? Data(answer.utf8) : Data() }),
        tell: { XCTFail("\($0) is no question") }
      )
      XCTAssertEqual(fingers.gestureRecognizerShouldBegin(fingers.pan), begins)
    }
  }

  @MainActor
  func testAPanThatIsLetGoStaysReadyForTheNextFinger() {
    let fingers = Fingers(on: UIView(), answers: Answers(ask: { _ in Data() }), tell: { _ in })
    fingers.letGo()
    XCTAssertTrue(fingers.pan.isEnabled)
  }

  @MainActor
  func testScrollersWaitForThePan() {
    let fingers = Fingers(on: UIView(), answers: Answers(ask: { _ in Data() }), tell: { _ in })
    let scroller = UIScrollView()
    let elsewhere = UIPanGestureRecognizer()
    UIView().addGestureRecognizer(elsewhere)
    XCTAssertTrue(
      fingers.gestureRecognizer(
        fingers.pan,
        shouldBeRequiredToFailBy: scroller.panGestureRecognizer
      )
    )
    XCTAssertFalse(
      fingers.gestureRecognizer(fingers.pan, shouldBeRequiredToFailBy: elsewhere)
    )
  }
}

extension Message {
  fileprivate var travelled: Spot? {
    guard case .slide(let slide) = self else { return nil }
    return slide.travelled
  }
}
