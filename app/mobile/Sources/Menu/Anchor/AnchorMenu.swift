import UIKit

@MainActor
final class AnchorMenu {
  private weak var host: UIView?
  private let symbols: SymbolShelf
  private let say: Message.Say

  init(
    in host: UIView,
    symbols: SymbolShelf,
    say: @escaping Message.Say
  ) {
    self.host = host
    self.symbols = symbols
    self.say = say
  }

  func show(_ request: MenuRequest) {
    guard let host else { return }
    let say = say
    let anchor = MenuAnchor(frame: request.anchor.rect) {
      say(.menuClosed(menu: request.id))
    }
    anchor.menu = MenuMaker(menu: request.id, symbols: symbols, say: say).menu(request.groups)
    host.addSubview(anchor)
    anchor.performPrimaryAction()
  }
}
