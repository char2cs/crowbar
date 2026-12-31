use sheet::{Alert, Button, Field, Role};
use sidebar::{Command, Confirmation, HostId, ProjectId, Question, RowId, SpaceIcon, Stakes};
use slotview::Confirm;

use crate::ask::purpose::Purpose;
use crate::ask::wrong::Wrong;

const CANCEL: &str = "Cancel";
pub(crate) const GO: &str = "go";
const PLAIN: &str = "plain";
pub(crate) const PICTURE: &str = "picture";
const NAME: &str = "Name";

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) enum Asked {
    RowName(RowId),
    SpaceName(ProjectId),
    FolderName {
        space: ProjectId,
        within: Option<RowId>,
    },
    Icon(ProjectId),
    NameFor {
        purpose: Purpose,
        host: HostId,
        folder: String,
    },
    Sure(Command),
}

impl Asked {
    fn id(&self) -> &'static str {
        match self {
            Self::RowName(_) => "rename",
            Self::SpaceName(_) => "rename-space",
            Self::FolderName { .. } => "new-folder",
            Self::Icon(_) => "space-icon",
            Self::NameFor { .. } => "name",
            Self::Sure(_) => "sure",
        }
    }

    pub(crate) fn is_answered_by(
        &self,
        alert: &str,
    ) -> bool {
        self.id() == alert
    }

    pub(crate) fn named(
        &self,
        (title, submit): (&str, &str),
        name: &str,
    ) -> Alert {
        let more = [
            (PICTURE, "Choose a picture…"),
            (PLAIN, "Use the standard icon"),
        ];
        let more = more.map(|(id, title)| Button {
            id: id.to_owned(),
            title: title.to_owned(),
            role: Role::Plain,
            enabled: true,
        });
        let placeholder = match self {
            Self::Icon(_) => "An emoji",
            _ => NAME,
        };
        let more = matches!(self, Self::Icon(_)).then_some(more);
        let field = Field {
            text: name.to_owned(),
            placeholder: Some(placeholder.to_owned()),
        };
        Alert {
            id: self.id().to_owned(),
            title: title.to_owned(),
            message: None,
            field: Some(field),
            buttons: [cancel(CANCEL)]
                .into_iter()
                .chain(more.into_iter().flatten())
                .chain([go(submit, Role::Main)])
                .collect(),
        }
    }

    pub(crate) fn command(
        self,
        button: &str,
        text: &str,
    ) -> Result<Option<Command>, Wrong> {
        if let (Self::Icon(project), PLAIN) = (&self, button) {
            let (project, icon) = (project.clone(), SpaceIcon::Default);
            return Ok(Some(Command::SetSpaceIcon { project, icon }));
        }
        if button != GO {
            return Ok(None);
        }
        let wrong = match &self {
            Self::Icon(_) => Wrong::NotAnEmoji,
            _ => Wrong::NoName,
        };
        self.done(text).map(Some).ok_or(wrong)
    }

    fn done(
        self,
        text: &str,
    ) -> Option<Command> {
        let name = Some(text.trim().to_owned()).filter(|name| !name.is_empty());
        match self {
            Self::Sure(command) => Some(command),
            Self::RowName(row) => Some(Command::Rename { row, name: name? }),
            Self::SpaceName(project) => Some(Command::RenameProject {
                project,
                name: name?,
            }),
            Self::FolderName { space, within } => Some(Command::CreateNamedFolder {
                space,
                within,
                name: name?,
            }),
            Self::Icon(project) => Some(Command::SetSpaceIcon {
                project,
                icon: SpaceIcon::emoji(text)?,
            }),
            Self::NameFor {
                purpose,
                host,
                folder,
            } => Some(purpose.command(&host, &folder, name?)),
        }
    }

    pub(crate) fn question(question: Question) -> (Self, Alert) {
        let role = match question.stakes {
            Stakes::Destructive => Role::Dangerous,
            Stakes::Disruptive => Role::Main,
        };
        let alert = Alert {
            id: String::new(),
            title: question.title,
            message: Some(question.body),
            field: None,
            buttons: vec![cancel(question.cancel), go(question.confirm, role)],
        };
        Self::sure(question.command, alert)
    }

    pub(crate) fn deletion(confirmation: &Confirmation) -> (Self, Alert) {
        let label = confirmation.confirm_label();
        let alert = Alert {
            id: String::new(),
            title: confirmation.title(),
            message: Some(confirmation.lead().to_owned()),
            field: None,
            buttons: vec![cancel(CANCEL), go(&label, Role::Dangerous)],
        };
        Self::sure(confirmation.command(), alert)
    }

    pub(crate) fn confirm(
        confirm: &Confirm,
        command: Command,
    ) -> (Self, Alert) {
        let label = Some(confirm.confirm_label.as_str()).filter(|label| !label.is_empty());
        let danger = confirm.destructive.then_some(Role::Dangerous);
        let role = danger.unwrap_or(Role::Main);
        let alert = Alert {
            id: String::new(),
            title: confirm.title.clone(),
            message: Some(confirm.body.clone()).filter(|body| !body.is_empty()),
            field: None,
            buttons: vec![cancel(CANCEL), go(label.unwrap_or("Confirm"), role)],
        };
        Self::sure(command, alert)
    }

    fn sure(
        command: Command,
        alert: Alert,
    ) -> (Self, Alert) {
        let asked = Self::Sure(command);
        let id = asked.id().to_owned();
        (asked, Alert { id, ..alert })
    }
}

pub(crate) fn again(
    alert: Alert,
    (text, wrong): (&str, Wrong),
) -> Alert {
    let field = alert.field.map(|field| Field {
        text: text.to_owned(),
        ..field
    });
    Alert {
        message: Some(wrong.to_string()),
        field,
        ..alert
    }
}

fn cancel(title: &str) -> Button {
    Button {
        id: "cancel".to_owned(),
        title: title.to_owned(),
        role: Role::Cancel,
        enabled: true,
    }
}

fn go(
    title: &str,
    role: Role,
) -> Button {
    Button {
        id: GO.to_owned(),
        title: title.to_owned(),
        role,
        enabled: true,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_name_becomes_the_command_and_an_empty_one_is_told() {
        let (row, space) = (RowId::from("a"), ProjectId::from("home"));
        let renamed = |name: &str| Command::Rename {
            row: row.clone(),
            name: name.to_owned(),
        };
        let icon = |icon| Command::SetSpaceIcon {
            project: space.clone(),
            icon,
        };
        let folder = Asked::FolderName {
            space: space.clone(),
            within: None,
        };
        let made = Command::CreateNamedFolder {
            space: space.clone(),
            within: None,
            name: "Later".to_owned(),
        };
        let rocket = SpaceIcon::Emoji("🚀".to_owned());
        let named = || Asked::RowName(row.clone());
        let marked = || Asked::Icon(space.clone());
        let cases = [
            (named(), GO, " Sync ", Ok(Some(renamed("Sync")))),
            (named(), GO, "  ", Err(Wrong::NoName)),
            (named(), "cancel", "Sync", Ok(None)),
            (folder, GO, "Later", Ok(Some(made))),
            (marked(), GO, "🚀", Ok(Some(icon(rocket)))),
            (marked(), GO, "too long", Err(Wrong::NotAnEmoji)),
            (marked(), PLAIN, "", Ok(Some(icon(SpaceIcon::Default)))),
        ];
        for (asked, button, text, wanted) in cases {
            assert_eq!(asked.command(button, text), wanted, "{text:?}");
        }
    }

    #[test]
    fn a_question_keeps_the_desktops_words() {
        let question = Question::kill(RowId::from("a"), "Sync");
        let (asked, alert) = Asked::question(question.clone());
        assert!(asked.is_answered_by(&alert.id));
        assert_eq!(alert.title, question.title);
        assert_eq!(alert.message, Some(question.body));
        let titles: Vec<&str> = alert.buttons.iter().map(|one| one.title.as_str()).collect();
        assert_eq!(titles, [question.cancel, question.confirm]);
        assert_eq!(asked.command(GO, ""), Ok(Some(question.command)));
    }
}
