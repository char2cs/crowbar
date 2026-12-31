import XCTest

@testable import Crowbar

final class CoverPlanTests: XCTestCase {
  private enum Act {
    case add
    case remove(Int)
    case left(Int)
    case hold(Int)
    case settle
  }

  private struct Case {
    let name: String
    let acts: [Act]
    let step: CoverPlan.Step
  }

  private let cases = [
    Case(name: "nothing to do", acts: [], step: .rest),
    Case(name: "the first", acts: [.add], step: .present(1)),
    Case(name: "one while another moves", acts: [.add, .add], step: .rest),
    Case(name: "one over another", acts: [.add, .settle, .add], step: .present(2)),
    Case(name: "taken before it is there", acts: [.add, .remove(1)], step: .rest),
    Case(name: "taken once it is there", acts: [.add, .remove(1), .settle], step: .dismiss(1)),
    Case(
      name: "asked for while another closes",
      acts: [.add, .settle, .remove(1), .add, .settle],
      step: .present(2)
    ),
    Case(
      name: "the lower of two is taken",
      acts: [.add, .settle, .add, .settle, .remove(1)],
      step: .dismiss(1)
    ),
    Case(
      name: "the upper comes back after the lower is gone",
      acts: [.add, .settle, .add, .settle, .remove(1), .settle],
      step: .present(2)
    ),
    Case(
      name: "left by the finger",
      acts: [.add, .settle, .hold(1), .left(1), .settle],
      step: .rest
    ),
    Case(name: "left while it comes", acts: [.add, .left(1), .add], step: .present(2)),
    Case(name: "held by the finger", acts: [.add, .settle, .hold(1), .add], step: .rest),
    Case(
      name: "let go by the finger",
      acts: [.add, .settle, .hold(1), .remove(1), .settle],
      step: .dismiss(1)
    ),
  ]

  func testTheNextStepBringsWhatIsShownToWhatIsWanted() {
    for item in cases {
      var plan = CoverPlan()
      let steps = item.acts.map { step(after: $0, on: &plan) }
      XCTAssertEqual(steps.last ?? plan.next(), item.step, item.name)
    }
  }

  func testACoverIsKnownUntilItIsNeitherWantedNorShown() {
    var plan = CoverPlan()
    let cover = plan.add()
    _ = plan.next()
    plan.remove(cover)
    XCTAssertFalse(plan.wants(cover))
    XCTAssertTrue(plan.knows(cover))
    plan.settle(plan.turn)
    _ = plan.next()
    XCTAssertFalse(plan.knows(cover))
  }

  func testAMoveThatIsOverDoesNotEndTheNextOne() {
    var plan = CoverPlan()
    _ = plan.add()
    _ = plan.next()
    let first = plan.turn
    plan.hold(1)
    plan.settle(first)
    XCTAssertTrue(plan.isMoving(plan.turn))
    plan.settle(plan.turn)
    XCTAssertFalse(plan.isMoving(plan.turn))
  }

  private func step(
    after act: Act,
    on plan: inout CoverPlan
  ) -> CoverPlan.Step {
    run(act, on: &plan)
    return plan.next()
  }

  private func run(
    _ act: Act,
    on plan: inout CoverPlan
  ) {
    switch act {
    case .add: _ = plan.add()
    case .remove(let cover): plan.remove(cover)
    case .left(let cover): plan.left(cover)
    case .hold(let cover): plan.hold(cover)
    case .settle: plan.settle(plan.turn)
    }
  }
}
