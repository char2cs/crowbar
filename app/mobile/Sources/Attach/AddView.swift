import SwiftUI

struct AddView: View {
  let add: AddContent
  let say: Message.Say
  let pick: (AddSource) -> Void
  let close: () -> Void
  @Environment(Look.self) private var look

  var body: some View {
    VStack(spacing: 0) {
      SheetBar(title: add.title, close: close)
      ScrollView { rows }.scrollBounceBehavior(.basedOnSize)
      foot.fixedSize(horizontal: false, vertical: true)
    }
    .background(look.surface.ignoresSafeArea())
    .crowbarUI()
  }

  private var rows: some View {
    VStack(alignment: .leading, spacing: Spacing.small) {
      SheetCard { ForEach(add.sources) { AddSourceRow(source: $0, pick: pick) } }
      add.note.map(quiet).padding(.horizontal, Spacing.large)
      if !add.files.isEmpty { files }
    }
    .padding(.horizontal, Spacing.large)
    .padding(.bottom, Spacing.small)
  }

  private var files: some View {
    SheetCard { ForEach(add.files) { AddFileRow(file: $0, say: say) } }
  }

  private var foot: some View {
    VStack(spacing: Spacing.small) {
      add.hint.map(quiet)
      PartButton(button: add.attach) { say(.attach) }
        .controlSize(.large)
        .buttonSizing(.flexible)
    }
    .padding(.horizontal, Spacing.large)
    .padding(.vertical, Spacing.small)
  }

  private var quiet: (String) -> AnyView {
    { AnyView(Text($0).crowbarUI(.footnote).foregroundStyle(look.quiet)) }
  }
}
