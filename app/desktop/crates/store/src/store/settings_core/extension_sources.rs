use std::sync::{Arc, Weak};

use protocol::HostId;
use settings::{
    Change, EXTENSION_RECORDS, EXTENSION_SAFE_MODE, Error, ExtensionSection, ExtensionSpec,
    RecordCommand, Records,
};

use crate::extensions::settings_lists::{self, APPROVE, ENABLED, RESTART, REVOKE, UNINSTALL};
use crate::extensions::{Command, HostExtensions, Row};
use crate::live::{Outcome, State};
use crate::store::settings_core::SettingsCore;

enum Source<'a> {
    Overview,
    SafeMode,
    Section(ExtensionSection, &'a str),
}

impl<'a> Source<'a> {
    fn of(source: &'a str) -> Option<Self> {
        match source {
            EXTENSION_RECORDS => return Some(Self::Overview),
            EXTENSION_SAFE_MODE => return Some(Self::SafeMode),
            _ => {},
        }
        let (name, extension) = source.split_once(':')?;
        [
            ExtensionSection::Header,
            ExtensionSection::Permissions,
            ExtensionSection::Activity,
        ]
        .into_iter()
        .find(|section| section.source("").strip_suffix(':') == Some(name))
        .map(|section| Self::Section(section, extension))
    }
}

impl SettingsCore {
    pub(crate) fn follow_extensions(self: &Arc<Self>) {
        let core = Arc::downgrade(self);
        self.extensions
            .on_contributions(move |_, _| Self::announce_extensions(&core));
    }

    fn announce_extensions(core: &Weak<Self>) {
        let Some(core) = core.upgrade() else {
            return;
        };
        core.push(Change::Records(EXTENSION_RECORDS.to_owned()));
        core.push(Change::Extensions);
    }

    pub(crate) fn extension_specs(&self) -> Vec<ExtensionSpec> {
        let Some(extensions) = self.host_extensions() else {
            return Vec::new();
        };
        extensions
            .entries()
            .into_iter()
            .map(|entry| ExtensionSpec::new(entry.id, entry.name))
            .collect()
    }

    pub(crate) fn extension_records(
        &self,
        source: &str,
    ) -> Option<Records> {
        let source = Source::of(source)?;
        let Some(extensions) = self.host_extensions() else {
            return Some(Records::Loading);
        };
        Some(Records::Ready(match source {
            Source::Overview => settings_lists::overview(&extensions.rows()),
            Source::SafeMode => {
                let blamed = extensions.safe_mode_active().then(|| extensions.blamed());
                settings_lists::safe_mode(blamed.as_deref())
            },
            Source::Section(section, id) => section_records(section, &extensions.rows(), id),
        }))
    }

    pub(crate) fn apply_extension(
        self: &Arc<Self>,
        (source, record): (&str, &str),
        command: &RecordCommand,
    ) -> Option<Result<(), Error>> {
        let source = Source::of(source)?;
        if *command == RecordCommand::Refresh {
            return Some(Ok(()));
        }
        let extensions = self.host_extensions()?;
        let Some(command) = extension_command(&source, record, command) else {
            return Some(Err(Error::Unavailable(format!(
                "{record} cannot be changed from here"
            ))));
        };
        self.run_extension_command(extensions, command);
        Some(Ok(()))
    }

    fn host_extensions(&self) -> Option<Arc<HostExtensions>> {
        let host = HostId::new(self.hub.read(State::engine_id)).ok()?;
        Some(self.extensions.on(&host))
    }

    fn run_extension_command(
        self: &Arc<Self>,
        extensions: Arc<HostExtensions>,
        command: Command,
    ) {
        let core = Arc::clone(self);
        self.handle.spawn(run_and_report(core, extensions, command));
    }

    fn refuse(
        &self,
        error: &crate::error::Error,
    ) {
        tracing::warn!(%error, "an extension command was refused");
        (self.outcome)(Outcome::Refused {
            title: "Couldn't change the extension".to_owned(),
            reason: error.reason(),
        });
    }
}

async fn run_and_report(
    core: Arc<SettingsCore>,
    extensions: Arc<HostExtensions>,
    command: Command,
) {
    if let Err(error) = extensions.run(command).await {
        core.refuse(&error);
    }
    core.push(Change::Records(EXTENSION_RECORDS.to_owned()));
}

fn section_records(
    section: ExtensionSection,
    rows: &[Row],
    id: &str,
) -> Vec<settings::Record> {
    let Some(row) = rows.iter().find(|row| row.id == id) else {
        return Vec::new();
    };
    match section {
        ExtensionSection::Header => settings_lists::header(row),
        ExtensionSection::Permissions => settings_lists::permissions(row),
        ExtensionSection::Activity => settings_lists::activity(row),
    }
}

fn extension_command(
    source: &Source<'_>,
    record: &str,
    command: &RecordCommand,
) -> Option<Command> {
    match (source, command) {
        (Source::Overview, command) => switched(record, command),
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
        (ExtensionSection::Permissions, RecordCommand::Run { action }) if action == APPROVE => {
            Some(Command::Approve {
                extension,
                capability,
            })
        },
        (ExtensionSection::Permissions, RecordCommand::Run { action }) if action == REVOKE => {
            Some(Command::Revoke {
                extension,
                capability,
            })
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
    fn each_extension_list_is_recognised_by_its_source_name() {
        let header = ExtensionSection::Header.source("dw");
        assert!(matches!(
            Source::of(EXTENSION_RECORDS),
            Some(Source::Overview)
        ));
        assert!(matches!(
            Source::of(EXTENSION_SAFE_MODE),
            Some(Source::SafeMode)
        ));
        assert!(matches!(
            Source::of(&header),
            Some(Source::Section(ExtensionSection::Header, "dw"))
        ));
        assert!(Source::of("hosts").is_none());
        assert!(Source::of("other:dw").is_none());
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
