#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct CommandSpec {
    pub(in crate::catalog) id: String,
    pub(in crate::catalog) title: String,
    pub(in crate::catalog) chord: String,
}
