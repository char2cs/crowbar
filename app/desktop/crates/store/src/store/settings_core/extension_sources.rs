use std::sync::Arc;

use protocol::HostId;
use settings::{
    Change, EXTENSION_RECORDS, EXTENSION_SAFE_MODE, Error, ExtensionSection, RecordCommand, Records,
};

use crate::extensions::settings_lists::{self, APPROVE, ENABLED, RESTART, REVOKE, UNINSTALL};
use crate::extensions::{Command, HostExtensions, Row};
use crate::live::Outcome;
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
                settings_lists::safe_mode(extensions.safe_mode_active(), &extensions.blamed())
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
        let host = HostId::new(self.hub.read(|state| state.engine_id())).ok()?;
        Some(self.extensions.on(&host))
    }

    fn run_extension_command(
        self: &Arc<Self>,
        extensions: Arc<HostExtensions>,
        command: Command,
    ) {
        let core = Arc::clone(self);
        self.handle.spawn(async move {
            let failed = extensions.run(command).await.err();
            if let Some(error) = failed {
                tracing::warn!(%error, "an extension command was refused");
                (core.outcome)(Outcome::Refused {
                    title: "Couldn't change the extension".to_owned(),
                    reason: error.reason(),
                });
            }
            core.push(Change::Records(EXTENSION_RECORDS.to_owned()));
        });
    }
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
    let extension = match source {
        Source::Section(_, id) => (*id).to_owned(),
        Source::Overview => record.to_owned(),
        Source::SafeMode => return None,
    };
    match (source, command) {
        (
            Source::Overview | Source::Section(ExtensionSection::Header, _),
            RecordCommand::SetFlag { flag, on },
        ) if flag == ENABLED => Some(match on {
            true => Command::Enable(extension),
            false => Command::Disable(extension),
        }),
        (Source::Section(ExtensionSection::Header, _), RecordCommand::Run { action })
            if action == UNINSTALL =>
        {
            Some(Command::Uninstall(extension))
        },
        (Source::Section(ExtensionSection::Activity, _), RecordCommand::Run { action })
            if action == RESTART =>
        {
            Some(Command::Restart(extension))
        },
        (Source::Section(ExtensionSection::Permissions, _), RecordCommand::Run { action })
            if action == APPROVE =>
        {
            Some(Command::Approve {
                extension,
                capability: record.to_owned(),
            })
        },
        (Source::Section(ExtensionSection::Permissions, _), RecordCommand::Run { action })
            if action == REVOKE =>
        {
            Some(Command::Revoke {
                extension,
                capability: record.to_owned(),
            })
        },
        _ => None,
    }
}
