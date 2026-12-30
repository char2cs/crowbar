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

  func lay(_ controller: UIViewController) {
    guard let top else { return }
    moves.present(controller, top) {}
  }

  func take(_ cover: Int) {
    plan.remove(cover)
    run()
  }

  func close(_ controller: UIViewController) {
    guard let cover = covers.first(where: { $1.controller === controller })?.key else { return }
    take(cover)
  }

  func leave(_ controller: UIViewController) {
    guard let (cover, open) = covers.first(where: { $1.controller === controller }) else { return }
    guard plan.knows(cover) else { return }
    let wanted = plan.wants(cover)
    plan.left(cover)
    if wanted { open.left() }
    settle()
  }

  private func run() {
    switch plan.next() {
    case .rest: forget()
    case .present(let cover): present(cover)
    case .dismiss(let cover): dismiss(cover)
    }
  }

  private func settle() {
    plan.settle()
    run()
  }

  private func forget() {
    covers = covers.filter { plan.knows($0.key) }
  }

  private func present(_ cover: Int) {
    guard let controller = covers[cover]?.controller, let top else { return settle() }
    if controller.presentationController is UISheetPresentationController {
      controller.presentationController?.delegate = self
    }
    moves.present(controller, top) { [weak self] in self?.settle() }
  }

  private func dismiss(_ cover: Int) {
    guard let below = covers[cover]?.controller.presentingViewController else { return settle() }
    moves.dismiss(below) { [weak self] in self?.settle() }
  }

  private var top: UIViewController? {
    var top = root
    while let next = top?.presentedViewController, !next.isBeingDismissed { top = next }
    return top
  }
}

extension Covers: UIAdaptivePresentationControllerDelegate {
  func presentationControllerWillDismiss(_ presentation: UIPresentationController) {
    guard let transition = presentation.presentedViewController.transitionCoordinator else {
      return
    }
    plan.hold()
    transition.animate(alongsideTransition: nil) { [weak self] context in
      if context.isCancelled { self?.settle() }
    }
  }

  func presentationControllerDidDismiss(_ presentation: UIPresentationController) {
    leave(presentation.presentedViewController)
  }
}
