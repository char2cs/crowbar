import SwiftUI

struct WrittenField: View {
  let label: String
  let placeholder: String?
  @Bindable var draft: Draft
  @Environment(Look.self) private var look
  @Environment(Pen.self) private var pen
  @FocusState private var writing: Bool

  var body: some View {
    TextField(label, text: $draft.text, prompt: placeholder.map(Text.init))
      .crowbarUI()
      .textInputAutocapitalization(.never)
      .autocorrectionDisabled()
      .submitLabel(.done)
      .focused($writing)
      .padding(.horizontal, Spacing.medium)
      .frame(minHeight: Metric.tapTarget)
      .background(look.surface, in: .capsule)
      .accessibilityLabel(label)
      .onChange(of: writing) { hold() }
      .onDisappear { pen.leave(draft) }
  }

  private var hold: () -> Void {
    { writing ? pen.take(draft) : pen.leave(draft) }
  }
}
