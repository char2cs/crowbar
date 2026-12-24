import UIKit
import WebKit

@available(iOS 26.0, *)
final class RowMenu: NSObject {
  struct Confirm {
    let title: String
    let message: String
    let label: String
  }

  struct Action {
    let id: String
    let title: String
    let icon: String?
    let destructive: Bool
    let enabled: Bool
    let confirm: Confirm?

    var attributes: UIMenuElement.Attributes {
      let danger: UIMenuElement.Attributes = destructive ? .destructive : []
      let blocked: UIMenuElement.Attributes = enabled ? [] : .disabled
      return danger.union(blocked)
    }
  }

  private final class Anchor: UIButton {
    var onDisplay: (() -> Void)?
    var onGone: (() -> Void)?

    override func contextMenuInteraction(
      _ interaction: UIContextMenuInteraction,
      willDisplayMenuFor configuration: UIContextMenuConfiguration,
      animator: (any UIContextMenuInteractionAnimating)?
    ) {
      super
        .contextMenuInteraction(
          interaction,
          willDisplayMenuFor: configuration,
          animator: animator
        )
      onDisplay?()
    }

    override func contextMenuInteraction(
      _ interaction: UIContextMenuInteraction,
      willEndFor configuration: UIContextMenuConfiguration,
      animator: (any UIContextMenuInteractionAnimating)?
    ) {
      super.contextMenuInteraction(interaction, willEndFor: configuration, animator: animator)
      guard let animator else { return onGone?() ?? () }
      animator.addCompletion { [weak self] in self?.onGone?() }
    }
  }

  private weak var page: WKWebView?
  private weak var host: UIView?
  private let send: (ChromeIntent) -> Void
  private var menuUp = false
  private var pendingConfirm: UIAlertController?

  init(
    page: WKWebView,
    host: UIView,
    send: @escaping (ChromeIntent) -> Void
  ) {
    self.page = page
    self.host = host
    self.send = send
  }

  func take(
    _ type: String,
    _ body: [String: Any]
  ) -> Bool {
    switch type {
    case "rowDrag":
      (body["active"] as? Bool ?? false ? Haptics.system.lift : Haptics.system.tap)()
      return true
    case "rowMenu":
      guard let rowId = body["rowId"] as? String else { return true }
      let rect = body["rect"] as? [String: Double] ?? [:]
      open(
        row: rowId,
        rect: CGRect(
          x: rect["x"] ?? 0,
          y: rect["y"] ?? 0,
          width: rect["width"] ?? 0,
          height: rect["height"] ?? 0
        ),
        actions: (body["actions"] as? [[String: Any]] ?? []).compactMap(Self.action)
      )
      return true
    default:
      return false
    }
  }

  static func action(_ raw: [String: Any]) -> Action? {
    guard let id = raw["id"] as? String, let title = raw["title"] as? String else { return nil }
    let confirm = (raw["confirm"] as? [String: Any])
      .map {
        Confirm(
          title: $0["title"] as? String ?? title,
          message: $0["message"] as? String ?? "",
          label: $0["confirmLabel"] as? String ?? title
        )
      }
    return Action(
      id: id,
      title: title,
      icon: raw["icon"] as? String,
      destructive: raw["destructive"] as? Bool ?? false,
      enabled: raw["enabled"] as? Bool ?? true,
      confirm: confirm
    )
  }

  private func open(
    row: String,
    rect: CGRect,
    actions: [Action]
  ) {
    guard !menuUp, !actions.isEmpty, let page, let host else { return }
    let anchor = Anchor(frame: page.convert(rect, to: host))
    anchor.menu = menu(actions, row: row)
    anchor.showsMenuAsPrimaryAction = true
    anchor.onDisplay = { [weak self] in self?.menuUp = true }
    anchor.onGone = { [weak self, weak anchor] in
      anchor?.removeFromSuperview()
      self?.menuGone()
    }
    host.addSubview(anchor)
    Haptics.system.lift()
    anchor.performPrimaryAction()
  }

  private func menu(
    _ actions: [Action],
    row: String
  ) -> UIMenu {
    let item = { [weak self] (action: Action) in
      UIAction(
        title: action.title,
        image: action.icon.flatMap(CrowbarIcon.init(named:))?.image(size: IconSize.large),
        attributes: action.attributes
      ) { [weak self] _ in self?.pick(action, row: row) }
    }
    let safe = actions.filter { !$0.destructive }.map(item)
    let destructive = actions.filter(\.destructive).map(item)
    return UIMenu(
      children: safe
        + (destructive.isEmpty
          ? []
          : [
            UIMenu(options: .displayInline, children: destructive)
          ])
    )
  }

  private func menuGone() {
    menuUp = false
    if let alert = pendingConfirm {
      pendingConfirm = nil
      present(alert)
    }
  }

  private func pick(
    _ action: Action,
    row: String
  ) {
    let picked = ChromeIntent.of("rowAction", ["rowId": row, "actionId": action.id])
    guard let confirm = action.confirm else { return send(picked) }
    let alert = UIAlertController(
      title: confirm.title,
      message: confirm.message,
      preferredStyle: .alert
    )
    alert.addAction(UIAlertAction(title: "Cancel", style: .cancel))
    alert.addAction(
      UIAlertAction(
        title: confirm.label,
        style: action.destructive ? .destructive : .default,
        handler: { [weak self] _ in self?.send(picked) }
      )
    )
    guard menuUp else { return present(alert) }
    pendingConfirm = alert
  }

  private func present(_ alert: UIAlertController) {
    guard let presenter = page?.window?.rootViewController else { return }
    Dialogs.topmost(presenter).present(alert, animated: true)
  }
}
