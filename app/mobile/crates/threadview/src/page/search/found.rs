use sidebar::{HostId, Project, ProjectId, Row};

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) enum Found {
    Space {
        project: Project,
        host: Option<String>,
    },
    Thread {
        host: HostId,
        space: ProjectId,
        row: Box<Row>,
        place: Option<String>,
        indent: u8,
    },
}
