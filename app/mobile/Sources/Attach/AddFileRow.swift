import SwiftUI

struct AddFileRow: View {
  let file: AddFile
  let say: Message.Say
  @Environment(Look.self) private var look

  var body: some View {
    HStack(spacing: RowMetrics.gap) {
      details
      file.state.mark.map { SymbolView($0).foregroundStyle(look.quiet) }
      if case .failed(retry: true) = file.state { retry }
      SymbolButton(symbol: .own(.cross)) { say(.removeFile(file: file.id)) }
        .foregroundStyle(look.quiet)
        .accessibilityLabel("Remove \(file.name)")
    }
    .accessibilityIdentifier(file.id)
  }

  private var details: some View {
    VStack(alignment: .leading, spacing: Spacing.tight) {
      PartLabel(title: file.name, detail: file.detail, icon: nil, tone: tone)
      if case .uploading(let percent) = file.state { progress(percent) }
    }
  }

  private var progress: (Double) -> ProgressView<EmptyView, EmptyView> {
    { ProgressView(value: $0, total: Metric.percentTotal) }
  }

  private var retry: some View {
    Button("Retry") { say(.retryFile(file: file.id)) }
      .buttonStyle(.glass)
      .accessibilityLabel("Retry \(file.name)")
  }

  private var tone: Color? {
    guard case .failed = file.state else { return nil }
    return look.danger
  }
}
