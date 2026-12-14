use std::sync::{Arc, Weak};

use protocol::HostId;
use settings::{Change, EXTENSION_RECORDS, Error, ExtensionSpec, RecordCommand, Records, Review};

use self::commands::extension_command;
use self::source::{Source, section_records};
use self::spec::spec_of;
use self::values::{held_value, json_value};
use crate::extensions::settings_lists;
use crate::extensions::{Command, HostExtensions};
use crate::live::SettingScope;
use crate::live::{Outcome, State};
use crate::reads::active_project;
use crate::store::settings_core::SettingsCore;

mod commands;
mod source;
mod space;
mod spec;
mod values;

impl SettingsCore {
    pub(crate) fn follow_extensions(self: &Arc<Self>) {
        let core = Arc::downgrade(self);
        self.extensions
            .on_contributions(move |_, _| Self::announce_extensions(&core));
        let hub = Arc::clone(&self.hub);
        let core = Arc::downgrade(self);
        let active = self.active_space();
        self.handle.spawn(space::watch(hub, core, active));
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
        let scope = self.hub.read(State::setting_scope);
        self.extension_values_on(&scope)
    }

    pub(crate) fn extension_values_on(
        &self,
        scope: &SettingScope,
    ) -> Vec<(String, settings::Value)> {
        let Some(extensions) = self.host_extensions_on(&scope.engine) else {
            return Vec::new();
        };
        extensions
            .entries()
            .iter()
            .flat_map(|entry| entry.settings.iter())
            .filter_map(|decl| {
                let space = decl.space_of(scope.space.as_deref());
                let held = extensions.setting(&decl.key, space.as_deref())?;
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
        let entries = extensions.entries();
        let declared = entries
            .iter()
            .flat_map(|entry| entry.settings.iter())
            .find(|decl| decl.key == key.as_str());
        let Some((json, decl)) = json_value(value).zip(declared) else {
            return false;
        };
        let command = Command::PutSetting {
            key: key.as_str().to_owned(),
            value: json,
            space: decl.space_of(self.active_space().as_deref()),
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

    fn active_space(&self) -> Option<String> {
        self.hub
            .read(active_project)
            .map(|project| project.as_str().to_owned())
    }

    fn host_extensions(&self) -> Option<Arc<HostExtensions>> {
        self.host_extensions_on(&self.hub.read(State::engine_id))
    }

    fn host_extensions_on(
        &self,
        engine: &str,
    ) -> Option<Arc<HostExtensions>> {
        let host = HostId::new(engine).ok()?;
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
    let put = match &command {
        Command::PutSetting { key, space, .. } => Some((key.clone(), space.clone())),
        _ => None,
    };
    if let Err(error) = extensions.run(command).await {
        core.refuse(&error);
    }
    core.push(Change::Records(EXTENSION_RECORDS.to_owned()));
    let held = put.and_then(|(key, space)| {
        let value = held_value(&extensions.setting(&key, space.as_deref())?)?;
        Some((key, value))
    });
    if let Some((key, value)) = held {
        core.push(Change::Setting(settings::Key::new(key), value));
    }
}

#[cfg(test)]
mod tests {
    use serde_json::json;
    use settings::{Key, Value};

    use crate::test_support::SettingsRig;

    pub(super) const DENSE: &str = "git.dense";
    pub(super) const WIDE: &str = "git.wide";
    const DENSE_PATH: &str = "/v1/settings/git.dense";
    const WIDE_PATH: &str = "/v1/settings/git.wide";
    const CONTRIBUTIONS: &str = r#"{"extensions":[{"id":"git","name":"Git","settings":[{"key":"git.dense","type":"boolean","default":false,"scope":"space"},{"key":"git.wide","type":"boolean","default":false,"scope":"global"}]}]}"#;
    const RECORDS: &str = r#"{"extensions":[],"safeMode":{"active":false,"blamed":[]}}"#;
    const HELD: &str =
        r#"[{"key":"git.dense","space":"p","value":"true"},{"key":"git.wide","value":"true"}]"#;
    const CREATED_AT: u64 = 9;

    pub(super) async fn rig_with_settings() -> SettingsRig {
        let rig = SettingsRig::open(&[]);
        let reads = [
            ("/v1/extensions/contributions", CONTRIBUTIONS),
            ("/v1/extensions", RECORDS),
            ("/v1/permissions", "[]"),
            ("/v1/settings", HELD),
        ];
        for (path, body) in reads {
            rig.extensions.ok("GET", path, body);
        }
        for path in [DENSE_PATH, WIDE_PATH] {
            rig.extensions.ok("PUT", path, "{}");
        }
        let extensions = rig.core.host_extensions().unwrap();
        extensions.connect().await.unwrap();
        rig
    }

    pub(super) fn choose(
        rig: &SettingsRig,
        space: &str,
    ) {
        let created = json!({
            "t": "entity", "scope": "spaces", "kind": "project", "id": space, "v": CREATED_AT,
            "data": {"id": space, "name": "N", "order": -1}
        })
        .to_string();
        rig.core.hub.edit(|state| {
            state.apply("local", daemonapi::Frame::decode(&created).unwrap());
            state.spaces.choose("local", space);
        });
    }

    fn written(rig: &SettingsRig) -> Vec<(String, Option<serde_json::Value>)> {
        rig.extensions
            .seen()
            .into_iter()
            .filter(|call| call.method == "PUT")
            .map(|call| (call.path, call.body))
            .collect()
    }

    #[tokio::test]
    async fn a_space_scoped_setting_reads_and_writes_the_active_space_and_a_global_one_ignores_it()
    {
        let rig = rig_with_settings().await;
        let (dense, wide) = (Key::new(DENSE), Key::new(WIDE));
        let on = Some(Value::Bool(true));
        assert_eq!(rig.core.get(&dense), on);
        assert_eq!(rig.core.get(&wide), on);
        choose(&rig, "q");
        assert_eq!(rig.core.get(&dense), None);
        assert_eq!(rig.core.get(&wide), on);
        rig.core.set(&dense, Value::Bool(false));
        rig.core.set(&wide, Value::Bool(false));
        rig.called(DENSE_PATH).await;
        rig.called(WIDE_PATH).await;
        let sent = written(&rig);
        let dense_body = json!({"value": false, "space": "q"});
        let wide_body = json!({"value": false});
        assert!(sent.contains(&(DENSE_PATH.to_owned(), Some(dense_body))));
        assert!(sent.contains(&(WIDE_PATH.to_owned(), Some(wide_body))));
    }
}
