use settings::{ExtensionSection, RecordCommand};

use super::source::Source;
use crate::extensions::Command;
use crate::extensions::declaration::settings_lists::{
    ACCEPT, APPROVE, APPROVE_GRANT, ENABLED, RESTART, REVOKE, UNINSTALL,
};

pub(super) fn extension_command(
    source: &Source<'_>,
    record: &str,
    command: &RecordCommand,
) -> Option<Command> {
    match (source, command) {
        (Source::Overview, command) => switched(record, command)
            .or_else(|| approved(record, command))
            .or_else(|| accepted(record, command)),
        (Source::Section(section, id), command) => section_command(*section, id, record, command),
        _ => None,
    }
}

fn switched(
    extension: &str,
    command: &RecordCommand,
) -> Option<Command> {
    let extension = extension.to_owned();
    match command {
        RecordCommand::SetFlag { flag, on: true } if flag == ENABLED => {
            Some(Command::Enable(extension))
        },
        RecordCommand::SetFlag { flag, on: false } if flag == ENABLED => {
            Some(Command::Disable(extension))
        },
        _ => None,
    }
}

fn approved(
    extension: &str,
    command: &RecordCommand,
) -> Option<Command> {
    let RecordCommand::Run { action } = command else {
        return None;
    };
    let capability = action.strip_prefix(APPROVE_GRANT)?;
    Some(Command::Approve {
        extension: extension.to_owned(),
        capability: capability.to_owned(),
    })
}

fn accepted(
    extension: &str,
    command: &RecordCommand,
) -> Option<Command> {
    let RecordCommand::Run { action } = command else {
        return None;
    };
    (action == ACCEPT).then(|| Command::Accept(extension.to_owned()))
}

fn section_command(
    section: ExtensionSection,
    id: &str,
    record: &str,
    command: &RecordCommand,
) -> Option<Command> {
    let extension = id.to_owned();
    let capability = record.to_owned();
    if section == ExtensionSection::Header
        && let Some(switch) = switched(id, command)
    {
        return Some(switch);
    }
    match (section, command) {
        (ExtensionSection::Header, RecordCommand::Run { action }) if action == UNINSTALL => {
            Some(Command::Uninstall(extension))
        },
        (ExtensionSection::Activity, RecordCommand::Run { action }) if action == RESTART => {
            Some(Command::Restart(extension))
        },
        (ExtensionSection::Permissions, RecordCommand::Run { action }) => {
            grant_command(action, extension, capability)
        },
        _ => None,
    }
}

fn grant_command(
    action: &str,
    extension: String,
    capability: String,
) -> Option<Command> {
    match action {
        APPROVE => Some(Command::Approve {
            extension,
            capability,
        }),
        REVOKE => Some(Command::Revoke {
            extension,
            capability,
        }),
        _ => None,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn run(action: &str) -> RecordCommand {
        RecordCommand::Run {
            action: action.to_owned(),
        }
    }

    fn enable() -> RecordCommand {
        RecordCommand::SetFlag {
            flag: "enabled".to_owned(),
            on: true,
        }
    }

    fn disable() -> RecordCommand {
        RecordCommand::SetFlag {
            flag: "enabled".to_owned(),
            on: false,
        }
    }

    fn id(text: &str) -> String {
        text.to_owned()
    }

    #[test]
    fn the_switch_and_the_header_commands_reach_the_extension() {
        let header = Source::Section(ExtensionSection::Header, "dw");
        let cases = [
            (&Source::Overview, enable(), Some(Command::Enable(id("dw")))),
            (&header, disable(), Some(Command::Disable(id("dw")))),
            (
                &header,
                run("uninstall"),
                Some(Command::Uninstall(id("dw"))),
            ),
            (&Source::Overview, run("review"), None),
            (
                &Source::Overview,
                run("accept"),
                Some(Command::Accept(id("dw"))),
            ),
            (
                &Source::Overview,
                run("approve:agents:start"),
                Some(Command::Approve {
                    extension: id("dw"),
                    capability: id("agents:start"),
                }),
            ),
            (&Source::SafeMode, run("revoke"), None),
        ];
        for (source, command, expected) in cases {
            assert_eq!(extension_command(source, "dw", &command), expected);
        }
    }

    #[test]
    fn the_activity_and_permission_commands_reach_the_extension() {
        let activity = Source::Section(ExtensionSection::Activity, "dw");
        let permissions = Source::Section(ExtensionSection::Permissions, "dw");
        let (extension, capability) = (id("dw"), id("mcp"));
        let approve = Command::Approve {
            extension: extension.clone(),
            capability: capability.clone(),
        };
        let revoke = Command::Revoke {
            extension,
            capability,
        };
        assert_eq!(
            extension_command(&activity, "dw", &run("restart")),
            Some(Command::Restart(id("dw")))
        );
        assert_eq!(
            extension_command(&permissions, "mcp", &run("approve")),
            Some(approve)
        );
        assert_eq!(
            extension_command(&permissions, "mcp", &run("revoke")),
            Some(revoke)
        );
    }
}
