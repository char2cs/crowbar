use gpui::FocusHandle;

#[derive(Debug, Clone)]
pub(in crate::settings_view) struct Opened {
    pub(super) extension: String,
    pub(super) host: Option<String>,
    pub(super) back: Option<FocusHandle>,
}
