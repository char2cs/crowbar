use std::sync::{Arc, Weak};

use protocol::HostId;
use settings::{
    Change, EXTENSION_RECORDS, EXTENSION_SAFE_MODE, Error, ExtensionSection, ExtensionSpec,
    RecordCommand, Records, Review,
};

use crate::extensions::settings_lists::{self, APPROVE, ENABLED, RESTART, REVOKE, UNINSTALL};
use crate::extensions::{Command, EntryView, HostExtensions, Row, SettingDecl};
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
            .map(|entry| spec_of(&entry))
            .collect()
    }

    pub(crate) fn extension_values(&self) -> Vec<(String, settings::Value)> {
        let Some(extensions) = self.host_extensions() else {
            return Vec::new();
        };
        extensions
            .entries()
            .iter()
            .flat_map(|entry| entry.settings.iter())
            .filter_map(|decl| {
                let held = extensions.setting(&decl.key, None)?;
                Some((decl.key.clone(), held_value(&held)?))
            })
            .collect()
    }

    pub(crate) fn put_extension_setting(
        self: &Arc<Self>,
        key: &settings::Key,
        value: &settings::Value,
    ) -> bool {
        let Some(extensions) = self.host_extensions() else {
            return false;
        };
        let declared = extensions
            .entries()
            .iter()
            .flat_map(|entry| entry.settings.iter())
            .any(|decl| decl.key == key.as_str());
        let Some(json) = json_value(value).filter(|_| declared) else {
            return false;
        };
        let command = Command::PutSetting {
            key: key.as_str().to_owned(),
            value: json,
            space: None,
        };
        self.run_extension_command(extensions, command);
        true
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

    pub(crate) fn extension_review(
        &self,
        id: &str,
    ) -> Option<Review> {
        let extensions = self.host_extensions()?;
        let remote = self.hub.read(|state| {
            let slot = state.engine_slot()?;
            slot.spec.endpoint.as_ref()?;
            Some(slot.spec.name.clone())
        });
        extensions.review(id, remote.as_deref())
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

fn spec_of(entry: &EntryView) -> ExtensionSpec {
    let spec = entry.settings.iter().filter_map(SettingDecl::spec).fold(
        ExtensionSpec::new(&entry.id, &entry.name),
        ExtensionSpec::setting,
    );
    Some(entry.settings_page.as_str())
        .filter(|page| !page.is_empty())
        .into_iter()
        .fold(spec, ExtensionSpec::settings_page)
}

async fn run_and_report(
    core: Arc<SettingsCore>,
    extensions: Arc<HostExtensions>,
    command: Command,
) {
    let put = match &command {
        Command::PutSetting { key, .. } => Some(key.clone()),
        _ => None,
    };
    if let Err(error) = extensions.run(command).await {
        core.refuse(&error);
    }
    core.push(Change::Records(EXTENSION_RECORDS.to_owned()));
    let held = put.and_then(|key| {
        let value = held_value(&extensions.setting(&key, None)?)?;
        Some((key, value))
    });
    if let Some((key, value)) = held {
        core.push(Change::Setting(settings::Key::new(key), value));
    }
}

fn held_value(json: &serde_json::Value) -> Option<settings::Value> {
    match json {
        serde_json::Value::Bool(flag) => Some(settings::Value::Bool(*flag)),
        serde_json::Value::Number(number) => number.as_f64().map(settings::Value::Number),
        serde_json::Value::String(text) => Some(settings::Value::Text(text.clone())),
        _ => None,
    }
}

fn json_value(value: &settings::Value) -> Option<serde_json::Value> {
    match value {
        settings::Value::Bool(flag) => Some(serde_json::Value::Bool(*flag)),
        settings::Value::Number(number) => serde_json::Number::from_f64(*number).map(Into::into),
        settings::Value::Text(text) => Some(serde_json::Value::String(text.clone())),
        _ => None,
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

    #[test]
    fn an_entrys_settings_and_page_become_native_rows_and_a_webview_section() {
        let entry: EntryView = serde_json::from_str(
            r#"{"id":"dw","name":"Workflows","settings":[
                {"key":"dw.fast","title":"Fast","type":"boolean","default":true},
                {"key":"dw.odd","type":"object","default":{}}],
               "settingsPage":"ui/index.html#settings"}"#,
        )
        .unwrap();
        let schema = settings::schema_with_extensions(&[spec_of(&entry)]).unwrap();
        let page = schema
            .pages()
            .iter()
            .find(|page| page.id().as_str() == "extension-dw")
            .unwrap();
        let webview = page.blocks().iter().find_map(|block| match block {
            settings::Block::Webview(section) => Some(section.entry().to_owned()),
            _ => None,
        });
        assert_eq!(webview.as_deref(), Some("ui/index.html#settings"));
        let rows = page
            .blocks()
            .iter()
            .filter(|block| matches!(block, settings::Block::Section(_)))
            .count();
        assert_eq!(rows, 1);
    }

    #[test]
    fn setting_values_cross_between_the_registry_and_the_rows() {
        let cases = [
            (serde_json::json!(true), settings::Value::Bool(true)),
            (serde_json::json!(2.5), settings::Value::Number(2.5)),
            (
                serde_json::json!("x"),
                settings::Value::Text("x".to_owned()),
            ),
        ];
        for (json, held) in cases {
            assert_eq!(held_value(&json), Some(held.clone()));
            assert_eq!(json_value(&held), Some(json));
        }
        assert_eq!(held_value(&serde_json::json!({})), None);
    }
}
