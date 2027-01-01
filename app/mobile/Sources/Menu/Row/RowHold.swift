import UIKit

@MainActor
final class RowHold: NSObject, UIContextMenuInteractionDelegate {
  private weak var host: UIView?
  private let symbols: SymbolShelf
  private let pictures: RowPictures
  private let answers: Answers
  private let say: Message.Say
  private var row: HeldRow?

  init(
    in host: UIView,
    symbols: SymbolShelf,
    pictures: RowPictures,
    wire: Wire
  ) {
    self.host = host
    self.symbols = symbols
    self.pictures = pictures
    answers = Answers(ask: wire.ask)
    say = wire.say
    super.init()
    host.addInteraction(UIContextMenuInteraction(delegate: self))
  }

  func clear() {
    for case let menu as UIContextMenuInteraction in host?.interactions ?? [] {
      menu.dismissMenu()
    }
  }

  func contextMenuInteraction(
    _ interaction: UIContextMenuInteraction,
    configurationForMenuAtLocation location: CGPoint
  ) -> UIContextMenuConfiguration? {
    guard let host, let found = RowReply.row(at: location, in: host, from: answers)
    else { return nil }
    pictures.draw(found, in: host)
    guard !found.groups.isEmpty else { return nil }
    row = found
    let maker = MenuMaker(menu: found.id, symbols: symbols, say: say)
    return UIContextMenuConfiguration(
      identifier: found.id as NSString,
      previewProvider: nil
    ) { _ in maker.menu(found.groups) }
  }

  func contextMenuInteraction(
    _ interaction: UIContextMenuInteraction,
    configuration: UIContextMenuConfiguration,
    highlightPreviewForItemWithIdentifier identifier: any NSCopying
  ) -> UITargetedPreview? { picture }

  func contextMenuInteraction(
    _ interaction: UIContextMenuInteraction,
    configuration: UIContextMenuConfiguration,
    dismissalPreviewForItemWithIdentifier identifier: any NSCopying
  ) -> UITargetedPreview? { picture }

  func contextMenuInteraction(
    _ interaction: UIContextMenuInteraction,
    willEndFor configuration: UIContextMenuConfiguration,
    animator: (any UIContextMenuInteractionAnimating)?
  ) {
    guard let row else { return }
    self.row = nil
    say(.menuClosed(menu: row.id))
  }

  private var picture: UITargetedPreview? {
    guard let row, let host else { return nil }
    return pictures.picture(of: row, in: host).preview(in: host)
  }
}
