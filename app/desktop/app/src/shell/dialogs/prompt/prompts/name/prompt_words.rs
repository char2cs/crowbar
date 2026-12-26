use crate::shell::dialogs::prompt::prompts::name::prefill;
#[derive(Debug, Clone, Copy)]
pub(crate) struct PromptWords {
    pub(super) dialog: &'static str,
    pub(super) title: &'static str,
    pub(super) label: &'static str,
    pub(super) placeholder: &'static str,
    pub(super) cancel_id: &'static str,
    pub(super) confirm_id: &'static str,
    pub(super) confirm: &'static str,
    pub(super) prefill: prefill::Prefill,
}
