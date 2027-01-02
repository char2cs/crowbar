import UIKit

@MainActor
final class RowHold: NSObject, UIContextMenuInteractionDelegate {
  private weak var host: UIView?
  private weak var list: RunningList?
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

  func watch(_ list: RunningList) {
    self.list = list
    list.addInteraction(UIContextMenuInteraction(delegate: self))
  }

  func clear() {
    let held = (host?.interactions ?? []) + (list?.interactions ?? [])
    for case let menu as UIContextMenuInteraction in held {
      menu.dismissMenu()
    }
  }

  func contextMenuInteraction(
    _ interaction: UIContextMenuInteraction,
    configurationForMenuAtLocation location: CGPoint
  ) -> UIContextMenuConfiguration? {
    guard let host, let found = held(by: interaction, at: location, in: host)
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

  private func held(
    by interaction: UIContextMenuInteraction,
    at location: CGPoint,
    in host: UIView
  ) -> HeldRow? {
    guard let list, interaction.view === list else {
      return RowReply.row(at: location, in: host, from: answers)
    }
    guard let (row, view) = list.row(at: location) else { return nil }
    let place = view.convert(view.bounds, to: host)
    let frame = Frame(
      left: place.minX,
      top: place.minY,
      width: place.width,
      height: place.height
    )
    return answers.read(RowReply.self, to: .holdRunning(row: row, frame: frame))?.row
  }

  private var picture: UITargetedPreview? {
    guard let row, let host else { return nil }
    return pictures.picture(of: row, in: host).preview(in: host)
  }
}
