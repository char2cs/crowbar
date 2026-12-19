use crate::shell::dialogs::prompt::prompts::file::pending_file::PendingFile;

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) enum PromptEvent {
    Confirmed(PendingFile),
    Dismissed,
}
