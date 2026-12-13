#[derive(Debug, Clone, Default, PartialEq, Eq)]
pub struct PanelContext {
    pub thread_id: Option<String>,
    pub folder_id: Option<String>,
}
