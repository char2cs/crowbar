use crate::shell::{Host, Project, Row};

/// One space of one host with the rows the sidebar shows for it.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct SearchSpace {
    pub host: Host,
    pub project: Project,
    pub rows: Vec<Row>,
}
