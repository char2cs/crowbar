import UIKit

@MainActor
final class RowHold: NSObject, UIContextMenuInteractionDelegate {
  private weak var host: UIView?
  private let symbols: SymbolShelf
  private let answers: Answers
  private let say: Message.Say
  private var row: HeldRow?

  init(
    in host: UIView,
    symbols: SymbolShelf,
    answers: Answers,
    say: @escaping Message.Say
  ) {
    self.host = host
    self.symbols = symbols
    self.answers = answers
    self.say = say
    super.init()
    host.addInteraction(UIContextMenuInteraction(delegate: self))
  }

  func contextMenuInteraction(
    _ interaction: UIContextMenuInteraction,
    configurationForMenuAtLocation location: CGPoint
  ) -> UIContextMenuConfiguration? {
    guard let found = RowReply.row(at: location, from: answers), !found.groups.isEmpty else {
      return nil
    }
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
    return RowPicture(row: row).preview(in: host)
  }
}
