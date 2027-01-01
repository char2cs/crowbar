import UIKit

final class RowElement: UIAccessibilityElement {
  private weak var screen: UIView?
  private let wire: Wire

  init(
    in container: UIView,
    over screen: UIView?,
    wire: Wire
  ) {
    self.screen = screen
    self.wire = wire
    super.init(accessibilityContainer: container)
  }

  override var accessibilityCustomActions: [UIAccessibilityCustomAction]? {
    get { held.map { RowActions(row: $0, say: wire.say).all } }
    set {}
  }

  private var held: HeldRow? {
    let frame = accessibilityFrameInContainerSpace
    let middle = CGPoint(x: frame.midX, y: frame.midY)
    guard let screen else { return nil }
    let found = RowReply.row(at: middle, in: screen, from: Answers(ask: wire.ask))
    return found?.id == accessibilityIdentifier ? found : nil
  }
}
