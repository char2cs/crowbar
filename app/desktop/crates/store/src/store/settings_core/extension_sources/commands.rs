use settings::{ExtensionSection, RecordCommand, ReviewPurpose};

use super::source::Source;
use crate::extensions::Command;
use crate::extensions::declaration::settings_lists::{ENABLED, RESTART, UNINSTALL};

pub(super) fn extension_command(
    source: &Source<'_>,
    record: &str,
    command: &RecordCommand,
) -> Option<Command> {
    match (source, command) {
        (Source::Overview, command) => {
            switched_off(record, command).or_else(|| agreed(record, command))
        },
        (Source::Section(section, id), command) => section_command(*section, id, command),
        _ => None,
    }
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

fn agreed(
    extension: &str,
    command: &RecordCommand,
) -> Option<Command> {
    let RecordCommand::Agreed { purpose, reviewed } = command else {
        return None;
    };
    let (extension, reviewed) = (extension.to_owned(), reviewed.clone());
    Some(match purpose {
        ReviewPurpose::TurnOn => Command::Enable {
            extension,
            reviewed,
        },
        ReviewPurpose::Update => Command::Accept {
            extension,
            reviewed,
        },
    })
}

fn section_command(
    section: ExtensionSection,
    id: &str,
    command: &RecordCommand,
) -> Option<Command> {
    let extension = id.to_owned();
    match (section, command) {
        (ExtensionSection::Uninstall, RecordCommand::Run { action }) if action == UNINSTALL => {
            Some(Command::Uninstall(extension))
        },
        (ExtensionSection::Trouble, RecordCommand::Run { action }) if action == RESTART => {
            Some(Command::Restart(extension))
        },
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

    fn agreement(purpose: ReviewPurpose) -> RecordCommand {
        RecordCommand::Agreed {
            purpose,
            reviewed: "d1".to_owned(),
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
                agreement(ReviewPurpose::TurnOn),
                Some(Command::Enable {
                    extension: id("dw"),
                    reviewed: id("d1"),
                }),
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
                agreement(ReviewPurpose::Update),
                Some(Command::Accept {
                    extension: id("dw"),
                    reviewed: id("d1"),
                }),
            ),
            (&Source::Overview, run("approve:agents:start"), None),
            (&Source::SafeMode, run("revoke"), None),
        ];
        for (source, command, expected) in cases {
            assert_eq!(extension_command(source, "dw", &command), expected);
        }
    }

    #[test]
    fn the_restart_command_reaches_the_extension() {
        let trouble = Source::Section(ExtensionSection::Trouble, "dw");
        assert_eq!(
            extension_command(&trouble, "dw", &run("restart")),
            Some(Command::Restart(id("dw")))
        );
    }
}
