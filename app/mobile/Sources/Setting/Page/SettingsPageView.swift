import SwiftUI

struct SettingsPageView: View {
  let page: SettingsPage
  let say: Message.Say
  let close: (() -> Void)?
  @Environment(Look.self) private var look

  var body: some View {
    SheetList(title: page.title, close: close) {
      if page.detail != nil { detail }
      ForEach(page.sections) { SettingsSectionView(section: $0, say: say) }
      if !page.buttons.isEmpty { buttons }
    }
    .scrollDismissesKeyboard(.interactively)
    .environment(\.editMode, .constant(page.hasGrips ? .active : .inactive))
  }

  private var detail: some View {
    WholeText(text: page.detail ?? "")
      .crowbarUI(.subheadline)
      .foregroundStyle(look.quiet)
      .listRowBackground(Color.clear)
  }

  private var buttons: some View {
    GrowingStack(spacing: Spacing.medium) { presses }
      .controlSize(.large)
      .buttonSizing(.flexible)
      .listRowBackground(Color.clear)
  }

  private var presses: some View {
    ForEach(page.buttons) { button in
      PartButton(button: button) { say(.press(id: button.id)) }
    }
  }
}
