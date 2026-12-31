use serde_json::json;
use sidebar::{Command, HostId, OwnerValues, ProjectId, RowId};

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) enum Purpose {
    Space,
    Owner {
        space: ProjectId,
        folder: Option<RowId>,
        extension: String,
        action: String,
        title: String,
        submit: String,
    },
}

impl Purpose {
    pub(crate) fn title(&self) -> &str {
        match self {
            Self::Space => "New space",
            Self::Owner { title, .. } => title,
        }
    }

    pub(crate) fn space(&self) -> Option<&ProjectId> {
        match self {
            Self::Space => None,
            Self::Owner { space, .. } => Some(space),
        }
    }

    pub(crate) fn submit(&self) -> &str {
        match self {
            Self::Space => "Create",
            Self::Owner { submit, .. } => submit,
        }
    }

    pub(crate) fn command(
        &self,
        host: &HostId,
        folder: &str,
        name: String,
    ) -> Command {
        match self {
            Self::Space => Command::CreateSpace {
                name,
                folder: folder.to_owned(),
                host: host.clone(),
            },
            Self::Owner {
                space,
                folder: within,
                extension,
                action,
                ..
            } => Command::OwnerAction {
                space: space.clone(),
                folder: within.clone(),
                extension: extension.clone(),
                action: action.clone(),
                values: Box::new(OwnerValues::Given(json!({"path": folder, "name": name}))),
            },
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_chosen_folder_goes_to_who_asked_for_it() {
        let host = HostId::from("box");
        let space = ProjectId::from("home");
        let import = Purpose::Owner {
            space: space.clone(),
            folder: None,
            extension: "git".to_owned(),
            action: "git.add-repo".to_owned(),
            title: "Import a Repo".to_owned(),
            submit: "Import".to_owned(),
        };
        let values = OwnerValues::Given(json!({"path": "/work/a", "name": "a"}));
        let cases = [
            (
                Purpose::Space,
                Command::CreateSpace {
                    name: "a".to_owned(),
                    folder: "/work/a".to_owned(),
                    host: host.clone(),
                },
            ),
            (
                import,
                Command::OwnerAction {
                    space,
                    folder: None,
                    extension: "git".to_owned(),
                    action: "git.add-repo".to_owned(),
                    values: Box::new(values),
                },
            ),
        ];
        for (purpose, wanted) in cases {
            assert_eq!(purpose.command(&host, "/work/a", "a".to_owned()), wanted);
        }
    }
}
