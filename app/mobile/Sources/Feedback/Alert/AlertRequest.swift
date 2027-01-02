import UIKit

struct AlertRequest: Decodable, Equatable {
  typealias Press = (UIAlertController, ActionButton) -> Void

  let id: String
  let title: String
  let message: String?
  let field: AlertField?
  let buttons: [ActionButton]

  @MainActor
  func controller(_ press: @escaping Press) -> UIAlertController {
    let alert = UIAlertController(title: title, message: message, preferredStyle: .alert)
    if let field { add(field, to: alert) }
    for button in buttons { add(button, to: alert, press) }
    return alert
  }

  @MainActor
  private func add(
    _ button: ActionButton,
    to alert: UIAlertController,
    _ press: @escaping Press
  ) {
    let pressed: (UIAlertAction) -> Void = { [weak alert] _ in
      if let alert { press(alert, button) }
    }
    let action = UIAlertAction(
      title: button.title,
      style: Self.style(button.role),
      handler: pressed
    )
    action.isEnabled = button.enabled
    alert.addAction(action)
    if button.role == .main { alert.preferredAction = action }
  }

  @MainActor
  private func add(
    _ field: AlertField,
    to alert: UIAlertController
  ) {
    alert.addTextField { input in
      input.text = field.text
      input.placeholder = field.placeholder
      input.clearButtonMode = .whileEditing
      input.autocapitalizationType = .none
      input.autocorrectionType = .no
      input.addAction(selecting, for: .editingDidBegin)
    }
  }

  @MainActor private var selecting: UIAction {
    UIAction { ($0.sender as? UITextField)?.selectAll(nil) }
  }

  private static func style(_ role: PartRole) -> UIAlertAction.Style {
    switch role {
    case .cancel: .cancel
    case .dangerous: .destructive
    case .plain, .main: .default
    }
  }
}
