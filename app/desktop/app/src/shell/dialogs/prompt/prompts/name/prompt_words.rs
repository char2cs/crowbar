use crate::shell::dialogs::prompt::prompts::name::prefill;
#[derive(Debug, Clone, Copy)]
pub(crate) struct PromptWords {
    pub(crate) dialog: &'static str,
    pub(crate) title: &'static str,
    pub(crate) label: &'static str,
    pub(crate) placeholder: &'static str,
    pub(super) cancel_id: &'static str,
    pub(super) confirm_id: &'static str,
    pub(crate) confirm: &'static str,
    pub(super) prefill: prefill::Prefill,
}
