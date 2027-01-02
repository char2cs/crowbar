import UIKit
import XCTest

@testable import Crowbar

final class RunningCardTests: XCTestCase {
  @MainActor
  func testItStandsAtTheBottomOnceRustSaysWhatRunsAndTakesOnlyItsOwnTouches() throws {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let rust = Rust()
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: rust.say)
    XCTAssertTrue(card.isHidden)
    card.show(.idle)
    XCTAssertEqual(rust.told, [.runningStands(height: 90, raised: false)])
    XCTAssertFalse(card.isHidden)
    XCTAssertEqual(card.surface.frame, CGRect(x: 10, y: 700, width: 380, height: 90))
    XCTAssertEqual(card.controls.frame, CGRect(x: 20, y: 20, width: 340, height: 50))
    let cases: [(CGPoint, Bool)] = [
      (CGPoint(x: 200, y: 750), true), (CGPoint(x: 200, y: 300), false),
    ]
    for (point, isTaken) in cases {
      let touched = stage.view.hitTest(point, with: nil)
      XCTAssertEqual(touched !== stage.view, isTaken, "\(point)")
    }
    card.isHidden = true
    XCTAssertTrue(card.isHidden)
  }

  @MainActor
  func testItStandsHigherWithRowsAndClosesForAnotherComputer() throws {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
    card.show(try Contract.read("requests", "running"))
    XCTAssertEqual(card.surface.frame, CGRect(x: 10, y: 518, width: 380, height: 272))
    card.settle(to: .raised)
    card.show(.idle)
    XCTAssertEqual(card.rest, .raised)
    card.show(try Contract.read("requests", "running"))
    card.withdraw()
    card.show(
      RunningContent(
        computer: "laptop",
        space: "home",
        heading: nil,
        rows: [],
        more: nil,
        spaces: [],
        empty: nil,
        search: "",
        newThread: "New thread",
        text: .usual
      )
    )
    XCTAssertEqual(card.rest, .closed)
  }

  @MainActor
  func testItFollowsTheTextSizeRustSendsAndItsButtonsStopWhereBarButtonsDo() throws {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
    let usual: RunningContent = try Contract.read("requests", "running")
    card.show(usual)
    let plain = card.surface.frame.height
    card.show(usual.lettered(.huge))
    card.layoutIfNeeded()
    XCTAssertGreaterThan(card.surface.frame.height, plain)
    XCTAssertEqual(card.controls.frame.height, 50 * 23 / 17, accuracy: 0.5)
    XCTAssertEqual(card.search.frame.height, 50 * 23 / 17, accuracy: 0.5)
    XCTAssertLessThanOrEqual(card.controls.offer.frame.maxX, card.controls.bounds.width)
    XCTAssertGreaterThanOrEqual(
      card.controls.words.frame.width,
      card.controls.words.intrinsicContentSize.width - 0.5
    )
  }

  @MainActor
  func testItsGroundIsThePagesOwnWhereverTheCardStands() throws {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
    card.show(.idle)
    let place: RunningPlace = try Contract.read("requests", "placeRunning")
    card.move(place)
    for rest in [CardPull.Rest.closed, .raised] {
      card.settle(to: rest)
      let seen = card.surface.ground.convert(card.surface.ground.bounds, to: card)
      XCTAssertEqual(seen, place.page.rect, "\(rest)")
    }
    XCTAssertEqual(card.surface.ground.veil.backgroundColor, place.veil.ink)
    XCTAssertEqual(card.surface.ground.above.alpha, CGFloat(place.come), accuracy: 0.001)
  }

  @MainActor
  func testNoLayerOfItEverStandsNowhereEvenBeforeItHasRoom() {
    let room = CGRect(x: 0, y: 0, width: 400, height: 800)
    let cases: [(CGRect, CardPull.Rest)] = [
      (.zero, .raised), (.zero, .closed), (room, .raised), (room, .closed),
    ]
    for (frame, rest) in cases {
      let host = UIView(frame: frame)
      let card = RunningCard(over: host, symbols: SymbolShelf(.main), say: { _ in })
      card.settle(to: rest)
      requireFinite(card.layer, "\(frame) \(rest)")
    }
  }

  @MainActor
  private func requireFinite(
    _ layer: CALayer,
    _ when: String
  ) {
    let place = [layer.position.x, layer.position.y, layer.bounds.width, layer.bounds.height]
    XCTAssertTrue(place.allSatisfy(\.isFinite), "\(when) \(place)")
    for sublayer in layer.sublayers ?? [] { requireFinite(sublayer, when) }
  }

  @MainActor
  func testPulledUpItStandsOverTheHeaderUntilItHasClosedAgain() {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let header = GlassLayer(over: stage.view)
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
    card.order = CardOrder(header: header)
    card.show(.idle)
    XCTAssertEqual(stage.view.subviews.first, card)
    card.settle(to: .raised)
    XCTAssertEqual(stage.view.subviews.last, card)
    XCTAssertEqual(card.layer.zPosition, header.layer.zPosition)
    card.settle(to: .closed)
    card.track.finish()
    XCTAssertEqual(stage.view.subviews.first, card)
    XCTAssertEqual(card.layer.zPosition, 0)
  }

  @MainActor
  func testPlacedAgainItStandsAsItWasHoweverItCameBack() throws {
    let place: RunningPlace = try Contract.read("requests", "placeRunning")
    for rest in [CardPull.Rest.closed, .raised] {
      let stage = Stage.lit()
      stage.window.isHidden = false
      let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
      card.show(.idle)
      card.move(place)
      card.settle(to: rest)
      card.withdraw()
      XCTAssertTrue(card.isHidden)
      card.move(place)
      XCTAssertFalse(card.isHidden, "\(rest)")
      XCTAssertEqual(card.rest, rest)
    }
  }

  @MainActor
  func testWithdrawnItGivesUpTheKeyboard() throws {
    let stage = Stage.lit()
    stage.window.makeKeyAndVisible()
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
    card.show(.idle)
    card.move(try Contract.read("requests", "placeRunning"))
    card.settle(to: .raised)
    card.track.finish()
    XCTAssertTrue(card.search.field.becomeFirstResponder())
    card.withdraw()
    XCTAssertFalse(card.search.field.isFirstResponder)
  }

  @MainActor
  func testTheWordStandsAtItsTopWheneverSomethingRunsAndTheSearchUnderIt() throws {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
    card.show(try Contract.read("requests", "running"))
    for progress: CGFloat in [0, 1] {
      card.stand(at: progress)
      XCTAssertEqual(card.label.frame.minY, 10, "\(progress)")
      XCTAssertEqual(card.label.alpha, 1, "\(progress)")
    }
    XCTAssertEqual(card.search.frame.minY, 38)
    card.stand(at: 0)
    XCTAssertEqual(card.list.frame.minY, 38)
    XCTAssertEqual(card.surface.accessibilityLabel, "Working")
    card.show(.idle)
    XCTAssertEqual(card.label.alpha, 0)
  }

  @MainActor
  func testItsCornerIsTheScreensOwnLessItsDistance() {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
    card.show(.idle)
    card.stand(at: 1)
    XCTAssertEqual(card.probe.frame, stage.view.bounds.insetBy(dx: 10, dy: 10))
    let screen = card.probe.effectiveRadius(corner: .bottomLeft)
    XCTAssertEqual(card.surface.corner, screen > 0 ? screen : 42, accuracy: 0.5)
  }

  @MainActor
  func testFlungEveryPartOfItStandsWhereOneProgressPutsIt() throws {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
    card.show(try Contract.read("requests", "running"))
    card.settle(to: .raised, push: 3)
    XCTAssertTrue(card.track.isMoving)
    requireStill(card.surface.layer, "under a spring")
    for progress: CGFloat in [0.2, 0.55, 0.9, 1] {
      card.track.step(progress)
      let bounds = card.surface.bounds
      XCTAssertEqual(card.surface.frame.height, 272 + (732 - 272) * progress, accuracy: 0.5)
      XCTAssertEqual(card.surface.frame.maxY, 790, accuracy: 0.5)
      XCTAssertEqual(card.surface.glass.frame, bounds, "\(progress)")
      XCTAssertEqual(card.surface.edge.frame, bounds, "\(progress)")
      XCTAssertEqual(card.surface.bed.frame, bounds.insetBy(dx: 1, dy: 1), "\(progress)")
      XCTAssertEqual(card.surface.shadow.frame, bounds.insetBy(dx: -48, dy: -48), "\(progress)")
      XCTAssertEqual(card.controls.frame.maxY, bounds.height - 20, accuracy: 0.5)
    }
  }

  @MainActor
  func testOnItsWayNothingOfItLiesOnTheSearch() throws {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
    card.show(try Contract.read("requests", "running"))
    for progress in stride(from: CGFloat(1), through: 0, by: -0.05) {
      card.stand(at: progress)
      guard card.search.alpha > 0 else { continue }
      requireUnderTheSearch(card, "\(progress)")
    }
  }

  @MainActor
  private func requireUnderTheSearch(
    _ card: RunningCard,
    _ when: String
  ) {
    for view in card.list.rows.values where view.alpha > 0 {
      let top = card.list.frame.minY + max(0, view.frame.minY)
      XCTAssertGreaterThanOrEqual(top, card.search.frame.maxY, when)
    }
  }

  @MainActor
  func testThePageRunsOutBehindItWithThePagesOwnGround() throws {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
    card.show(.idle)
    let place: RunningPlace = try Contract.read("requests", "placeRunning")
    let look: LookRequest = try Contract.read("requests", "look")
    card.move(place)
    card.follow(look.colors)
    for progress: CGFloat in [0, 1] {
      card.stand(at: progress)
      let page = place.page.rect
      XCTAssertEqual(card.apron.frame, page)
      let places = card.apron.fade.locations?.map { page.minY + $0.doubleValue * page.height }
      XCTAssertEqual(places?.first ?? 0, card.surface.frame.minY - 10, accuracy: 0.5)
      XCTAssertEqual(places?.last ?? 0, card.surface.frame.minY, accuracy: 0.5)
    }
    XCTAssertEqual(card.apron.ground.backgroundColor, look.colors.surface.ink)
    XCTAssertEqual(card.apron.ground.veil.backgroundColor, place.veil.ink)
    let order = try [card.apron, card.dim, card.surface]
      .map { try XCTUnwrap(card.subviews.firstIndex(of: $0)) }
    XCTAssertEqual(order, order.sorted())
  }

  @MainActor
  func testClosedItsSearchIsNeitherSeenNorFound() {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
    card.show(.idle)
    let cases: [(CGFloat, CGFloat)] = [(0, 0), (0.5, 0), (0.8, 0.5), (1, 1), (0, 0)]
    for (progress, alpha) in cases {
      card.stand(at: progress)
      XCTAssertEqual(card.search.alpha, alpha, accuracy: 0.001, "\(progress)")
      XCTAssertEqual(card.search.accessibilityElementsHidden, alpha == 0, "\(progress)")
    }
    card.stand(at: 1)
    XCTAssertEqual(card.search.frame.minY, 20)
  }

  @MainActor
  func testWithReducedMotionNothingOfItTravels() throws {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
    card.moves = { .fade }
    card.show(try Contract.read("requests", "running"))
    for rest in [CardPull.Rest.raised, .closed] {
      card.settle(to: rest)
      requireStill(card.layer, "\(rest)")
    }
  }

  @MainActor
  private func requireStill(
    _ layer: CALayer,
    _ when: String
  ) {
    let travels = (layer.animationKeys() ?? [])
      .filter {
        $0.hasPrefix("position") || $0.hasPrefix("bounds")
      }
    XCTAssertEqual(travels, [], "\(when) \(layer)")
    for sublayer in layer.sublayers ?? [] { requireStill(sublayer, when) }
  }

  @MainActor
  func testPulledUpItCoversThePageAndEscapeOrATapBesideItCloseIt() throws {
    let stage = Stage.lit()
    stage.window.isHidden = false
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
    card.show(.idle)
    XCTAssertFalse(card.accessibilityPerformEscape())
    card.controls.chevron.sendActions(for: .primaryActionTriggered)
    card.track.finish()
    XCTAssertEqual(card.rest, .raised)
    XCTAssertEqual(card.surface.frame, CGRect(x: 10, y: 58, width: 380, height: 732))
    XCTAssertTrue(card.accessibilityViewIsModal)
    XCTAssertEqual(card.controls.chevron.accessibilityLabel, "Show less")
    XCTAssertTrue(card.dim.isUserInteractionEnabled)
    XCTAssertFalse(stage.view.hitTest(CGPoint(x: 200, y: 20), with: nil) === stage.view)
    card.dim.sendActions(for: .touchUpInside)
    XCTAssertEqual(card.rest, .closed)
    XCTAssertFalse(card.accessibilityViewIsModal)
    XCTAssertEqual(card.controls.chevron.accessibilityLabel, "Show every working thread")
    card.controls.chevron.sendActions(for: .primaryActionTriggered)
    XCTAssertTrue(card.accessibilityPerformEscape())
    XCTAssertEqual(card.rest, .closed)
  }

  @MainActor
  func testItStaysUpWhileItIsAwayAndWearsTheLook() throws {
    let stage = Stage.lit()
    let card = RunningCard(over: stage.view, symbols: SymbolShelf(.main), say: { _ in })
    let look: LookRequest = try Contract.read("requests", "look")
    card.show(.idle)
    card.settle(to: .raised)
    card.isHidden = true
    card.show(.idle)
    XCTAssertEqual(card.rest, .raised)
    card.follow(look.colors)
    XCTAssertEqual(card.surface.ground.backgroundColor, look.colors.surface.ink)
    XCTAssertEqual(card.controls.words.textColor, look.colors.onAccent.ink)
  }
}
