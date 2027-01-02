#[derive(Debug, Clone, PartialEq, Eq)]
pub enum PageLoad {
    Begun(String),
    Over(String),
    Failed(String),
}
