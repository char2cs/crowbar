use std::sync::{Arc, Weak};

use protocol::HostId;
use settings::{Change, EXTENSION_RECORDS, Error, ExtensionSpec, RecordCommand, Records};

use self::commands::{extension_command, preceded_by_approvals};
use self::pages::listed;
use self::source::{Source, section_records};
use self::spec::spec_on;
use self::values::held_value;
use crate::extensions::declaration::settings_lists;
use crate::extensions::{Command, HostExtensions};
use crate::model::live::{Outcome, State};
use crate::model::sidebar::reads::active_project;
use crate::store::settings_core::SettingsCore;

mod commands;
mod pages;
mod setting_values;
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
        core.announce_values();
    }

    pub(crate) fn extension_specs(&self) -> Vec<ExtensionSpec> {
        let Some(extensions) = self.host_extensions() else {
            return Vec::new();
        };
        let active = self.active_space();
        let entries = extensions.entries();
        extensions
            .rows()
            .iter()
            .map(|row| spec_on(&extensions, (row, &entries), active.as_deref()))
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
            Source::Section(section, id) => {
                let row = listed(&extensions, id);
                section_records(section, row.as_ref(), &self.engine_place())
            },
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
        let commands = preceded_by_approvals(command, &extensions.rows());
        self.run_extension_commands(extensions, commands);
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

    fn run_extension_commands(
        self: &Arc<Self>,
        extensions: Arc<HostExtensions>,
        commands: Vec<Command>,
    ) {
        let core = Arc::clone(self);
        self.handle
            .spawn(run_and_report(core, extensions, commands));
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
    commands: Vec<Command>,
) {
    let put = commands.iter().find_map(|command| match command {
        Command::PutSetting { key, space, .. } => Some((key.clone(), space.clone())),
        _ => None,
    });
    match run_in_order(&extensions, commands).await {
        Ok(notice) => notice
            .into_iter()
            .for_each(|text| (core.outcome)(Outcome::Noted(text))),
        Err(error) => core.refuse(&error),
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

async fn run_in_order(
    extensions: &HostExtensions,
    commands: Vec<Command>,
) -> crate::error::Result<Option<String>> {
    let mut notice = None;
    for command in commands {
        notice = extensions.run(command).await?;
    }
    Ok(notice)
}

#[cfg(test)]
mod tests {
    use serde_json::json;
    use settings::{Change, Key, Value};

    use std::sync::Arc;

    use super::spec::spec_of;
    use super::{Command, Outcome, run_and_report};
    use crate::test_support::SettingsRig;

    pub(super) const DENSE: &str = "git.dense";
    pub(super) const WIDE: &str = "git.wide";
    pub(super) const DENSE_PATH: &str = "/v1/settings/git.dense";
    pub(super) const WIDE_PATH: &str = "/v1/settings/git.wide";
    pub(super) const CONTRIBUTIONS: &str = r#"{"extensions":[{"id":"git","name":"Git"}]}"#;
    const RECORDS: &str = r#"{"extensions":[{"id":"git","name":"Git","desired":"enabled","state":"running","settings":[{"key":"git.dense","type":"boolean","default":false,"scope":"space"},{"key":"git.wide","type":"boolean","default":false,"scope":"global"}]}],"safeMode":{"active":false,"blamed":[]}}"#;
    const HELD: &str =
        r#"[{"key":"git.dense","space":"p","value":"true"},{"key":"git.wide","value":"true"}]"#;
    const CREATED_AT: u64 = 9;

    const RESET: &str = r#"[{"key":"git.dense","space":"p","value":"true"},{"key":"git.wide","value":"false","reset":true}]"#;

    pub(super) async fn rig_with_settings() -> SettingsRig {
        rig_holding(HELD).await
    }

    pub(super) fn serve(
        rig: &SettingsRig,
        held: &str,
    ) {
        let reads = [
            ("/v1/extensions/contributions", CONTRIBUTIONS),
            ("/v1/extensions", RECORDS),
            ("/v1/permissions", "[]"),
            ("/v1/settings", held),
        ];
        for (path, body) in reads {
            rig.extensions.ok("GET", path, body);
        }
    }

    pub(super) async fn rig_holding(held: &str) -> SettingsRig {
        let rig = SettingsRig::open(&[]);
        serve(&rig, held);
        for path in [DENSE_PATH, WIDE_PATH] {
            rig.extensions.ok("PUT", path, "{}");
        }
        let extensions = rig.core.host_extensions().unwrap();
        extensions.connect().await.unwrap();
        rig
    }

    #[tokio::test]
    async fn a_removal_that_leaves_something_behind_tells_the_engines_notice() {
        const NOTICE: &str = "Saved passwords may remain in your keychain.";
        let rig = rig_with_settings().await;
        let answer = json!({"id": "git", "notice": NOTICE}).to_string();
        rig.extensions.ok("DELETE", "/v1/extensions/git", &answer);
        let extensions = rig.core.host_extensions().unwrap();
        let removal = Command::Uninstall("git".to_owned());
        run_and_report(Arc::clone(&rig.core), extensions, vec![removal]).await;
        let told = rig.told.lock().unwrap().clone();
        assert_eq!(told, [Outcome::Noted(NOTICE.to_owned())]);
    }

    #[tokio::test]
    async fn a_reset_setting_is_titled_on_its_page_and_announced_at_its_default() {
        let rig = rig_holding(RESET).await;
        let wide = Key::new(WIDE);
        rig.changes_until(|all| all.contains(&Change::Setting(wide.clone(), Value::Bool(false))))
            .await;
        let extensions = rig.core.host_extensions().unwrap();
        let row = extensions.rows().remove(0);
        let titled = spec_of((&row, &[]), |decl| decl.key == WIDE);
        assert_eq!(rig.core.extension_specs(), [titled]);
        assert_ne!(
            rig.core.extension_specs(),
            [spec_of((&row, &[]), |_| false)]
        );
    }

    const STARTING: &str =
        r#"{"success":false,"error":"Crowbar is starting","code":"daemon_migrating"}"#;

    #[tokio::test]
    async fn a_page_the_first_read_could_not_list_is_shown_once_a_later_read_succeeds() {
        let rig = SettingsRig::open(&[]);
        rig.extensions
            .answer(("GET", "/v1/extensions"), 503, STARTING);
        let extensions = rig.core.host_extensions().unwrap();
        assert!(extensions.connect().await.is_err());
        assert_eq!(rig.core.extension_specs(), []);
        serve(&rig, HELD);
        extensions.connect().await.unwrap();
        rig.changes_until(|all| all.contains(&Change::Extensions))
            .await;
        let row = extensions.rows().remove(0);
        assert_eq!(
            rig.core.extension_specs(),
            [spec_of((&row, &[]), |_| false)]
        );
    }

    const RUNNING: &str = r#"{"extensions":[{"id":"git","name":"Git","desired":"enabled","state":"running","settings":[{"key":"git.dense","type":"boolean","default":false,"scope":"space"},{"key":"git.wide","type":"boolean","default":false,"scope":"global"}]},{"id":"dw","name":"Workflows","desired":"disabled","state":"off"}],"safeMode":{"active":false,"blamed":[]}}"#;
    const OFF: &str = r#"{"extensions":[{"id":"git","name":"Git","desired":"disabled","state":"off","settings":[{"key":"git.dense","type":"boolean","default":false,"scope":"space"},{"key":"git.wide","type":"boolean","default":false,"scope":"global"}]},{"id":"dw","name":"Workflows","desired":"disabled","state":"off"}],"safeMode":{"active":false,"blamed":[]}}"#;

    const GRANTED: &str = r#"[
        {"extension":"dw","capability":"agents:start","state":"revoked"},
        {"extension":"dw","capability":"mcp","state":"needs-approval"},
        {"extension":"dw","capability":"secret","state":"approved"}
    ]"#;
    const APPROVAL: &str = "/v1/permissions";
    const ENABLE: &str = "/v1/extensions/dw/enable";

    async fn switched_off_with_a_revoked_grant() -> SettingsRig {
        let rig = rig_with_settings().await;
        rig.extensions.ok("GET", "/v1/permissions", GRANTED);
        standing(&rig, (OFF, r#"{"extensions":[]}"#)).await;
        rig
    }

    fn turn_on(rig: &SettingsRig) {
        let action = settings::RecordCommand::Run {
            action: "turn-on".to_owned(),
        };
        rig.core
            .apply(settings::EXTENSION_RECORDS, "dw", action)
            .unwrap();
    }

    #[tokio::test]
    async fn turning_on_gives_back_what_was_revoked_and_then_switches_on() {
        let rig = switched_off_with_a_revoked_grant().await;
        rig.extensions.ok("POST", APPROVAL, r#""dw:agents:start""#);
        rig.extensions.ok("POST", ENABLE, r#""dw""#);
        turn_on(&rig);
        rig.called(ENABLE).await;
        let revoked = json!({"extension": "dw", "grant": "agents:start"});
        assert_eq!(
            written(&rig),
            [
                (APPROVAL.to_owned(), Some(revoked)),
                (ENABLE.to_owned(), None),
            ]
        );
    }

    #[tokio::test]
    async fn an_approval_the_engine_refuses_leaves_the_extension_off() {
        let rig = switched_off_with_a_revoked_grant().await;
        rig.extensions.answer(("POST", APPROVAL), 503, STARTING);
        turn_on(&rig);
        rig.changes_until(|_| !rig.told.lock().unwrap().is_empty())
            .await;
        let paths: Vec<String> = written(&rig).into_iter().map(|(path, _)| path).collect();
        assert_eq!(paths, [APPROVAL]);
        let extensions = rig.core.host_extensions().unwrap();
        assert!(extensions.rows().iter().all(|row| !row.enabled()));
    }

    const CASES: [(&str, &str, &str); 2] = [
        ("one on, one off", RUNNING, CONTRIBUTIONS),
        ("both off", OFF, r#"{"extensions":[]}"#),
    ];

    pub(super) async fn standing(
        rig: &SettingsRig,
        (records, contributions): (&str, &str),
    ) {
        rig.extensions.ok("GET", "/v1/extensions", records);
        rig.extensions
            .ok("GET", "/v1/extensions/contributions", contributions);
        let extensions = rig.core.host_extensions().unwrap();
        extensions.connect().await.unwrap();
    }

    fn pages(rig: &SettingsRig) -> Vec<(String, String, usize)> {
        let schema = settings::schema_with_extensions(&rig.core.extension_specs()).unwrap();
        let pages = schema.pages().iter();
        pages
            .filter(|page| page.id().as_str().starts_with("extension-"))
            .map(|page| {
                let rows = page.rows().count();
                (page.id().as_str().to_owned(), page.label().to_owned(), rows)
            })
            .collect()
    }

    fn page_of(
        id: &str,
        title: &str,
        rows: usize,
    ) -> (String, String, usize) {
        (id.to_owned(), title.to_owned(), rows)
    }

    #[test]
    fn every_installed_extension_keeps_its_page_and_settings_when_it_is_off() {
        let runtime = tokio::runtime::Runtime::new().unwrap();
        let _entered = runtime.enter();
        let rig = runtime.block_on(rig_with_settings());
        let wanted = [
            page_of("extension-git", "Git", 2),
            page_of("extension-dw", "Workflows", 0),
        ];
        for (name, records, contributions) in CASES {
            runtime.block_on(standing(&rig, (records, contributions)));
            assert_eq!(pages(&rig), wanted, "{name}");
        }
    }

    const OFF_AT_START: &str = r#"{"extensions":[{"id":"git","name":"Git","desired":"disabled","state":"off","settings":[{"key":"git.wide","type":"boolean","default":false,"scope":"global"}],"settingsPage":"ui/index.html#settings"}],"safeMode":{"active":false,"blamed":[]}}"#;

    #[tokio::test]
    async fn an_extension_that_was_off_at_start_shows_its_rows_and_takes_a_change() {
        let rig = SettingsRig::open(&[]);
        serve(&rig, HELD);
        standing(&rig, (OFF_AT_START, r#"{"extensions":[]}"#)).await;
        rig.extensions.ok("PUT", WIDE_PATH, "{}");
        let wide = Key::new(WIDE);
        assert_eq!(pages(&rig), [page_of("extension-git", "Git", 1)]);
        assert_eq!(rig.core.get(&wide), Some(Value::Bool(true)));
        rig.core.set(&wide, Value::Bool(false));
        rig.called(WIDE_PATH).await;
        let body = json!({"value": false});
        assert_eq!(written(&rig), [(WIDE_PATH.to_owned(), Some(body))]);
        assert_eq!(rig.core.get(&wide), Some(Value::Bool(false)));
    }

    pub(super) fn choose(
        rig: &SettingsRig,
        space: &str,
    ) {
        let created = json!({
            "t": "entity", "scope": "spaces", "kind": "space", "id": space, "v": CREATED_AT,
            "data": {"id": space, "name": "N", "order": -1}
        })
        .to_string();
        rig.core.hub.edit(|state| {
            state.apply("local", daemonapi::Frame::decode(&created).unwrap());
            state.spaces.choose("local", space);
        });
    }

    pub(super) fn written(rig: &SettingsRig) -> Vec<(String, Option<serde_json::Value>)> {
        rig.extensions
            .seen()
            .into_iter()
            .filter(|call| call.method != "GET")
            .map(|call| (call.path, call.body))
            .collect()
    }
}
