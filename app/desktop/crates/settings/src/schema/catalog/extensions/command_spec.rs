#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct CommandSpec {
    pub(in crate::schema::catalog) id: String,
    pub(in crate::schema::catalog) title: String,
    pub(in crate::schema::catalog) chord: String,
}
