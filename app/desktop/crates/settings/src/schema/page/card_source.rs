#[derive(Debug, Clone, PartialEq, Eq, PartialOrd, Ord)]
pub enum CardSource {
    Agents,
    Extension(String),
}
