use gpui::FocusHandle;

#[derive(Debug, Clone)]
pub(crate) struct OpenedPermissions {
    pub(crate) extension: String,
    pub(crate) host: Option<String>,
    pub(crate) back: Option<FocusHandle>,
}
