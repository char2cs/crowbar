use sidebar::PendingFile;

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) enum PromptEvent {
    Confirmed(PendingFile),
    Dismissed,
}
