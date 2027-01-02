use settings::{Change, DEVICE_RECORDS};

use crate::error::Result;
use crate::model::live::fleet::catalog as providers;
use crate::model::live::fleet::turn::Turn;
use crate::store::settings_core::access::page::Page;
use crate::store::settings_core::agents::descriptor::descriptors;
use crate::store::settings_core::devices::engine_target::EngineTarget;
use crate::store::settings_core::devices::paired;
use crate::store::settings_core::storage::loadable::Loadable;
use crate::store::settings_core::{AGENTS, DESCRIPTORS, SettingsCore, locked};

impl SettingsCore {
    pub(crate) async fn read_anew(
        &self,
        target: &EngineTarget,
        page: Page,
    ) {
        let mut next = self.next_turn(Turn::First, target).await;
        while let Some(turn) = next {
            next = match self.ask(target, page).await {
                Ok(()) => None,
                Err(error) => self.next_turn(turn.unheard(&error), target).await,
            };
        }
    }

    async fn next_turn(
        &self,
        turn: Turn,
        target: &EngineTarget,
    ) -> Option<Turn> {
        turn.following(&self.hub, |state| target.slot_in(state))
            .await
    }

    pub(crate) async fn read_agents_anew(
        &self,
        target: &EngineTarget,
    ) {
        self.read_anew(target, Page::Agents).await;
        self.agents_saved();
    }

    async fn ask(
        &self,
        target: &EngineTarget,
        page: Page,
    ) -> Result<()> {
        match page {
            Page::Permission => self.ask_permission(target).await,
            Page::Access => self.ask_access(target).await,
            Page::Agents => self.ask_agents(target).await,
            Page::Devices => self.ask_devices(target).await,
        }
    }

    async fn ask_agents(
        &self,
        target: &EngineTarget,
    ) -> Result<()> {
        let agents = Loadable::Ready(providers::list(&target.client).await?);
        let reports = Loadable::Ready(descriptors::list(&target.client).await?);
        let kept = self.keep(target, || {
            *locked(&self.agents) = agents;
            *locked(&self.descriptors) = reports;
        });
        if kept.is_some() {
            self.push(Change::Records(AGENTS.to_owned()));
            self.push(Change::Records(DESCRIPTORS.to_owned()));
        }
        Ok(())
    }

    async fn ask_devices(
        &self,
        target: &EngineTarget,
    ) -> Result<()> {
        let devices = Loadable::Ready(paired(&target.client).await?);
        let kept = self.keep(target, || *locked(&self.devices) = devices);
        if kept.is_some() {
            self.push(Change::Records(DEVICE_RECORDS.to_owned()));
        }
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use settings::{DEVICE_CONNECTIONS, Key, RecordCommand, Value};

    use super::*;
    use crate::model::live::LinkState;
    use crate::store::settings_core::agents::PERMISSION;
    use crate::test_support::{SettingsRig, ids, level};

    const LEVEL: &str = "/v1/providers/permission-level";
    const ACCESS: &str = "/v1/access";
    const PROVIDERS: &str = "/v1/providers";
    const DESCRIPTORS: &str = "/v1/providers/descriptors";
    const MINE: &str = "/v1/providers/descriptors/mine";
    const CLIENTS: &str = "/v1/clients";
    const PHONE: &str = "/v1/clients/phone";
    const LOST: u16 = 502;
    const UNREACHED: u16 = 503;

    struct Case {
        act: fn(&SettingsRig),
        call: (&'static str, &'static str),
        read: &'static str,
        before: &'static str,
        after: &'static str,
        is_done: fn(&SettingsCore) -> bool,
    }

    #[derive(Debug, Clone, Copy, PartialEq)]
    enum End {
        Done,
        Undone,
    }

    impl Case {
        fn answer(
            &self,
            end: End,
        ) -> &'static str {
            match end {
                End::Done => self.after,
                End::Undone => self.before,
            }
        }
    }

    const BOTH: &str = r#"[{"id":"a","enabled":true},{"id":"mine","enabled":true,"custom":true}]"#;
    const ON: &str =
        r#"{"enabled":true,"address":"0.0.0.0:3737","reachable":[],"fingerprint":"f"}"#;
    const OFF: &str =
        r#"{"enabled":false,"address":"0.0.0.0:3737","reachable":[],"fingerprint":"f"}"#;
    const PAIRED: &str = r#"[{"id":"phone","name":"Phone","pairedAt":"2026-01-02T12:00:00Z","lastSeen":"2026-01-02T12:00:00Z"}]"#;

    fn run(
        rig: &SettingsRig,
        (source, record): (&str, &str),
        action: &str,
    ) {
        let action = action.to_owned();
        let command = RecordCommand::Run { action };
        rig.core.apply(source, record, command).unwrap();
    }

    fn disable(rig: &SettingsRig) {
        let flag = settings::AGENT_ENABLED.into();
        let command = RecordCommand::SetFlag { flag, on: false };
        rig.core.apply(AGENTS, "mine", command).unwrap();
    }

    fn lists(
        core: &SettingsCore,
        (source, record): (&str, &str),
    ) -> bool {
        ids(core, source).is_some_and(|ids| ids.iter().any(|id| id == record))
    }

    fn is_disabled(core: &SettingsCore) -> bool {
        let agents = locked(&core.agents);
        let known = agents.ready().map_or_default(Vec::as_slice);
        let mut mine = known.iter().filter(|agent| agent.id == "mine");
        mine.any(|agent| agent.enabled != Some(true).into())
    }

    const CASES: [Case; 6] = [
        Case {
            act: |rig| {
                rig.core
                    .set(&Key::new(PERMISSION), Value::Text("full-auto".into()));
            },
            call: ("PUT", LEVEL),
            read: LEVEL,
            before: r#"{"level":"guarded"}"#,
            after: r#"{"level":"full-auto"}"#,
            is_done: |core| level(core).as_deref() == Some("full-auto"),
        },
        Case {
            act: |rig| {
                rig.core
                    .set(&Key::new(DEVICE_CONNECTIONS), Value::Bool(true));
            },
            call: ("PUT", ACCESS),
            read: ACCESS,
            before: OFF,
            after: ON,
            is_done: |core| core.get(&Key::new(DEVICE_CONNECTIONS)) == Some(Value::Bool(true)),
        },
        Case {
            act: |rig| run(rig, (AGENTS, "mine"), "remove"),
            call: ("DELETE", MINE),
            read: PROVIDERS,
            before: BOTH,
            after: r#"[{"id":"a","enabled":true}]"#,
            is_done: |core| !lists(core, (AGENTS, "mine")),
        },
        Case {
            act: disable,
            call: ("PUT", PROVIDERS),
            read: PROVIDERS,
            before: BOTH,
            after: r#"[{"id":"a","enabled":true},{"id":"mine","enabled":false,"custom":true}]"#,
            is_done: is_disabled,
        },
        Case {
            act: |rig| rig.core.upload_descriptor(b"id: new\n".to_vec()),
            call: ("POST", DESCRIPTORS),
            read: PROVIDERS,
            before: BOTH,
            after: r#"[{"id":"a","enabled":true},{"id":"new","enabled":true,"custom":true}]"#,
            is_done: |core| lists(core, (AGENTS, "new")),
        },
        Case {
            act: |rig| run(rig, (DEVICE_RECORDS, "phone"), "revoke"),
            call: ("DELETE", PHONE),
            read: CLIENTS,
            before: PAIRED,
            after: "[]",
            is_done: |core| !lists(core, (DEVICE_RECORDS, "phone")),
        },
    ];

    fn reads(
        rig: &SettingsRig,
        path: &str,
    ) -> usize {
        let seen = rig.daemon.seen();
        let asked = seen.iter();
        asked
            .filter(|call| call.method == "GET" && call.path == path)
            .count()
    }

    async fn opened(case: &Case) -> SettingsRig {
        let rig = SettingsRig::open(&[
            ("GET", LEVEL, r#"{"level":"guarded"}"#),
            ("GET", ACCESS, OFF),
            ("GET", PROVIDERS, BOTH),
            ("GET", DESCRIPTORS, "[]"),
            ("GET", CLIENTS, PAIRED),
        ]);
        rig.until(|core| ids(core, DEVICE_RECORDS).is_some()).await;
        rig.daemon.proxied(case.call, LOST, protocol::ANSWER_LOST);
        rig
    }

    async fn read_after(
        rig: &SettingsRig,
        (path, count): (&str, usize),
    ) {
        while reads(rig, path) <= count {
            tokio::task::yield_now().await;
        }
    }

    async fn settled(
        rig: &SettingsRig,
        case: &Case,
        end: End,
    ) {
        rig.until(|core| (case.is_done)(core) == (end == End::Done))
            .await;
        assert_eq!(*locked(&rig.told), [], "{:?} {end:?}", case.call);
    }

    async fn is_told_by_the_living_connection(
        case: &Case,
        end: End,
    ) {
        let rig = opened(case).await;
        rig.daemon.ok("GET", case.read, case.answer(end));
        let before = reads(&rig, case.read);
        (case.act)(&rig);
        read_after(&rig, (case.read, before)).await;
        settled(&rig, case, end).await;
    }

    async fn is_told_once_the_connection_is_back(
        case: &Case,
        end: End,
    ) {
        let rig = opened(case).await;
        rig.daemon
            .proxied(("GET", case.read), UNREACHED, protocol::HOST_UNREACHABLE);
        let before = reads(&rig, case.read);
        (case.act)(&rig);
        read_after(&rig, (case.read, before)).await;
        let link = |link| rig.core.hub.edit(|state| state.link("local", link));
        link(LinkState::Down);
        let shown = rig.core.records(AGENTS);
        assert!(matches!(shown, settings::Records::Ready(_)), "{shown:?}");
        assert_eq!(*locked(&rig.told), [], "{:?}", case.call);
        rig.daemon.ok("GET", case.read, case.answer(end));
        link(LinkState::Live);
        read_after(&rig, (case.read, before + 1)).await;
        settled(&rig, case, end).await;
    }

    async fn each_way(case: &Case) {
        is_told_by_the_living_connection(case, End::Done).await;
        is_told_by_the_living_connection(case, End::Undone).await;
        is_told_once_the_connection_is_back(case, End::Done).await;
        is_told_once_the_connection_is_back(case, End::Undone).await;
    }

    async fn run_all() {
        for case in &CASES {
            each_way(case).await;
        }
    }

    #[tokio::test]
    async fn a_change_whose_answer_was_lost_is_told_by_what_the_computer_holds() {
        const STUCK: std::time::Duration = std::time::Duration::from_secs(20);
        let ended = tokio::time::timeout(STUCK, run_all()).await;
        assert!(ended.is_ok(), "the page never asked again");
    }
}
