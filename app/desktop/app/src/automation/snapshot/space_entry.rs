use serde::Serialize;
use sidebar::{ActiveSpace, Project, ProjectId, SpaceList};

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub(crate) struct SpaceEntry {
    id: String,
    name: String,
    active: bool,
}

impl SpaceEntry {
    pub(crate) fn listed<S: SpaceList + ActiveSpace>(source: &S) -> Vec<Self> {
        let active = source.active_project();
        source
            .projects()
            .into_iter()
            .map(|project| Self::of(project, active.as_ref()))
            .collect()
    }

    fn of(
        project: Project,
        active: Option<&ProjectId>,
    ) -> Self {
        Self {
            active: active == Some(&project.id),
            id: project.id.as_str().to_owned(),
            name: project.name,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use sidebar::{HostId, Mark};

    fn project(id: &str) -> Project {
        Project {
            id: ProjectId::from(id),
            name: id.to_uppercase(),
            mark: Mark::Fallback,
            host: HostId::from("local"),
        }
    }

    #[test]
    fn only_the_active_project_is_marked_active() {
        let active = ProjectId::from("a");
        let cases = [(Some(&active), true), (None, false)];
        for (chosen, expected) in cases {
            let entry = SpaceEntry::of(project("a"), chosen);
            assert_eq!((entry.id.as_str(), entry.name.as_str()), ("a", "A"));
            assert_eq!(entry.active, expected, "{chosen:?}");
        }
    }
}
