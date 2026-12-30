use settings::{ExtensionSection, RecordCommand};

use super::source::Source;
use crate::extensions::declaration::permissions::grant_state::GrantState;
use crate::extensions::declaration::settings_lists::{
    ACCEPT, APPROVE, APPROVE_GRANT, ENABLED, RESTART, REVOKE, TURN_ON, UNINSTALL,
};
use crate::extensions::{Command, Row};

pub(super) fn extension_command(
    source: &Source<'_>,
    record: &str,
    command: &RecordCommand,
) -> Option<Command> {
    match (source, command) {
        (Source::Overview, command) => switched_off(record, command)
            .or_else(|| approved(record, command))
            .or_else(|| turned_on(record, command))
            .or_else(|| accepted(record, command)),
        (Source::Section(section, id), command) => section_command(*section, id, record, command),
        _ => None,
    }
}

pub(super) fn preceded_by_approvals(
    command: Command,
    rows: &[Row],
) -> Vec<Command> {
    let Command::Enable(id) = &command else {
        return vec![command];
    };
    let id = id.clone();
    let grants = rows.iter().filter(|row| row.id == id);
    let revoked = grants
        .flat_map(|row| &row.grants)
        .filter(|grant| grant.state == GrantState::Revoked);
    let approvals = revoked.map(|grant| Command::Approve {
        extension: id.clone(),
        capability: grant.capability.clone(),
    });
    approvals.chain([command]).collect()
}

fn switched_off(
    extension: &str,
    command: &RecordCommand,
) -> Option<Command> {
    let RecordCommand::SetFlag { flag, on: false } = command else {
        return None;
    };
    (flag == ENABLED).then(|| Command::Disable(extension.to_owned()))
}

fn turned_on(
    extension: &str,
    command: &RecordCommand,
) -> Option<Command> {
    let RecordCommand::Run { action } = command else {
        return None;
    };
    (action == TURN_ON).then(|| Command::Enable(extension.to_owned()))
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
    match (section, command) {
        (ExtensionSection::Uninstall, RecordCommand::Run { action }) if action == UNINSTALL => {
            Some(Command::Uninstall(extension))
        },
        (ExtensionSection::Trouble, RecordCommand::Run { action }) if action == RESTART => {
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

    fn switched_on() -> RecordCommand {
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
    fn the_switch_and_the_uninstall_reach_the_extension() {
        let removal = Source::Section(ExtensionSection::Uninstall, "dw");
        let cases = [
            (&Source::Overview, switched_on(), None),
            (
                &Source::Overview,
                run("turn-on"),
                Some(Command::Enable(id("dw"))),
            ),
            (
                &Source::Overview,
                disable(),
                Some(Command::Disable(id("dw"))),
            ),
            (&removal, disable(), None),
            (
                &removal,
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
    fn the_restart_and_permission_commands_reach_the_extension() {
        let trouble = Source::Section(ExtensionSection::Trouble, "dw");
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
            extension_command(&trouble, "dw", &run("restart")),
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
