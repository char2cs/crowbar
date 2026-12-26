#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Opens {
    IdeTab(String),
    Sidebar(String),
}
