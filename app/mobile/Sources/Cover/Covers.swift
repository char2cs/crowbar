import UIKit

@MainActor
final class Covers: NSObject {
  private struct Cover {
    let controller: UIViewController
    let left: @MainActor () -> Void
  }

  private var plan = CoverPlan()
  private var covers: [Int: Cover] = [:]
  private let moves: CoverMoves
  private weak var root: UIViewController?

  init(
    over root: UIViewController,
    moves: CoverMoves = .animated
  ) {
    self.root = root
    self.moves = moves
  }

  @discardableResult
  func put(
    _ controller: UIViewController,
    left: @escaping @MainActor () -> Void
  ) -> Int {
    let cover = plan.add()
    covers[cover] = Cover(controller: controller, left: left)
    run()
    return cover
  }

  func take(_ cover: Int) {
    plan.remove(cover)
    run()
  }

  func clear() {
    for cover in plan.wanted {
      plan.remove(cover)
      covers[cover]?.left()
    }
    run()
  }

  func close(_ controller: UIViewController) {
    guard let cover = cover(of: controller) else { return }
    take(cover)
  }

  func leave(_ controller: UIViewController) {
    guard let cover = cover(of: controller) else { return }
    lose(cover)
    run()
  }

  private func cover(of controller: UIViewController) -> Int? {
    covers.first { $1.controller === controller }?.key
  }

  private func lose(_ cover: Int) {
    guard plan.knows(cover) else { return }
    let wanted = plan.wants(cover)
    plan.left(cover)
    if wanted { covers[cover]?.left() }
  }

  private func run() {
    moves.next { [weak self] in self?.step() }
  }

  private func step() {
    if plan.isDue { loseWhatIsGone() }
    guard plan.isDue, !waits() else { return forget() }
    switch plan.next() {
    case .rest: forget()
    case .present(let cover): present(cover)
    case .dismiss(let cover): dismiss(cover)
    }
  }

  private func settle(_ turn: Int) {
    plan.settle(turn)
    run()
  }

  private func forget() {
    covers = covers.filter { plan.knows($0.key) }
  }

  private func loseWhatIsGone() {
    let chain = chain
    for cover in plan.shown where !chain.contains(where: { $0 === covers[cover]?.controller }) {
      lose(cover)
    }
  }

  private func waits() -> Bool {
    guard let last = chain.last else { return false }
    let turn = plan.hold(nil)
    if moves.wait(last, { [weak self] in self?.settle(turn) }) { return true }
    plan.settle(turn)
    return false
  }

  private func present(_ cover: Int) {
    guard let controller = covers[cover]?.controller,
      let top = chain.last(where: { !$0.isBeingDismissed })
    else { return refuse(cover) }
    if controller.presentationController is UISheetPresentationController {
      controller.presentationController?.delegate = self
    }
    let turn = plan.turn
    moves.present(controller, top) { [weak self] in self?.settle(turn) }
    guard plan.isMoving(turn), top.presentedViewController !== controller else { return }
    refuse(cover)
  }

  private func dismiss(_ cover: Int) {
    let turn = plan.turn
    guard let controller = covers[cover]?.controller,
      let below = chain.first(where: { $0.presentedViewController === controller })
    else { return settle(turn) }
    moves.dismiss(below) { [weak self] in self?.settle(turn) }
    guard plan.isMoving(turn),
      below.presentedViewController === controller,
      !controller.isBeingDismissed
    else { return }
    settle(turn)
  }

  private func refuse(_ cover: Int) {
    lose(cover)
    run()
  }

  private var chain: [UIViewController] {
    Array(sequence(first: root) { $0?.presentedViewController }.compactMap { $0 })
  }
}

extension Covers: UIAdaptivePresentationControllerDelegate {
  func presentationControllerWillDismiss(_ presentation: UIPresentationController) {
    let controller = presentation.presentedViewController
    guard let transition = controller.transitionCoordinator else { return }
    let turn = plan.hold(cover(of: controller))
    transition.animate(alongsideTransition: nil) { [weak self] context in
      if context.isCancelled { self?.settle(turn) }
    }
  }

  func presentationControllerDidDismiss(_ presentation: UIPresentationController) {
    leave(presentation.presentedViewController)
  }
}
