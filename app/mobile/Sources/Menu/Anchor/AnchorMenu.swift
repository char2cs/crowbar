import UIKit

@MainActor
final class AnchorMenu {
  private weak var host: UIView?
  private let symbols: SymbolShelf
  private let say: Message.Say
  private var open: [String: MenuAnchor] = [:]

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
    let anchor = MenuAnchor(frame: request.anchor.rect) { [weak self, say] in
      self?.open[request.id] = nil
      say(.menuClosed(menu: request.id))
    }
    anchor.menu = MenuMaker(menu: request.id, symbols: symbols, say: say).menu(request.groups)
    open[request.id] = anchor
    host.addSubview(anchor)
    anchor.performPrimaryAction()
  }

  func close(_ id: String) {
    open[id]?.close()
  }

  func clear() {
    for anchor in open.values { anchor.close() }
  }
}
