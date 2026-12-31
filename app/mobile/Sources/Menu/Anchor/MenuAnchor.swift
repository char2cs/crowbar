import UIKit

final class MenuAnchor: UIButton {
  private let gone: () -> Void

  init(
    frame: CGRect,
    gone: @escaping () -> Void
  ) {
    self.gone = gone
    super.init(frame: frame)
    showsMenuAsPrimaryAction = true
    isAccessibilityElement = false
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  func close() {
    isEnabled = false
    contextMenuInteraction?.dismissMenu()
  }

  override func contextMenuInteraction(
    _ interaction: UIContextMenuInteraction,
    willEndFor configuration: UIContextMenuConfiguration,
    animator: (any UIContextMenuInteractionAnimating)?
  ) {
    super.contextMenuInteraction(interaction, willEndFor: configuration, animator: animator)
    guard let animator else { return leave() }
    animator.addCompletion { [weak self] in self?.leave() }
  }

  private func leave() {
    removeFromSuperview()
    gone()
  }
}
