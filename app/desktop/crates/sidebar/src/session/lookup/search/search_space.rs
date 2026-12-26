use crate::session::{Host, Project, Row};

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct SearchSpace {
    pub host: Host,
    pub project: Project,
    pub rows: Vec<Row>,
}
