import SwiftUI

struct ControlView: View {
  let control: SettingsControl
  let say: Message.Say

  var body: some View {
    switch control {
    case .toggle, .select, .number, .button: hand
    case .segmented, .text, .texts: wide
    case .readout, .mark, .open: still
    }
  }

  @ViewBuilder private var hand: some View {
    switch control {
    case .toggle(let toggle): SwitchControl(setting: toggle, say: say)
    case .select(let select): SelectControl(setting: select, say: say)
    case .number(let number): NumberControl(setting: number, say: say)
    case .button(let button):
      PartButton(button: button.button) { say(.press(id: button.button.id)) }
    default: EmptyView()
    }
  }

  @ViewBuilder private var wide: some View {
    switch control {
    case .segmented(let segmented): SegmentedControl(setting: segmented, say: say)
    case .text(let text): TextControl(setting: text, say: say)
    case .texts(let texts): TextsControl(setting: texts, say: say)
    default: EmptyView()
    }
  }

  @ViewBuilder private var still: some View {
    switch control {
    case .readout(let readout): ReadoutText(text: readout.text)
    case .mark(let mark): MarkView(setting: mark)
    case .open(let open): OpenMark(setting: open)
    default: EmptyView()
    }
  }
}
