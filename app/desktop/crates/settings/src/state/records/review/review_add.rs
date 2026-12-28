#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ReviewAdd {
    pub kind: &'static str,
    pub names: Vec<String>,
}
