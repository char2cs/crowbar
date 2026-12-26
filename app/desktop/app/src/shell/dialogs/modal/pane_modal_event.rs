#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum PaneModalEvent {
    AskDismiss,
    Close,
    OpenApproval,
}
