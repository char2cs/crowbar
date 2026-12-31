mod carried_record;
mod host_links;

use std::collections::BTreeSet;
use std::sync::Arc;

use daemonapi::Call;
use settings::Value;

use crate::extensions::Command;
use crate::store::settings_core::storage::file_store::stored_value::to_json;
use crate::store::settings_core::{SettingsCore, locked};

impl SettingsCore {
    pub(super) fn follow_git_carry(self: &Arc<Self>) {
        if carried_record::old_settings(&locked(&self.values)).is_empty() {
            return;
        }
        self.handle.spawn(Arc::clone(self).carry_while_held());
    }

    async fn carry_while_held(self: Arc<Self>) {
        let mut started = BTreeSet::new();
        let mut listed = BTreeSet::new();
        while let Some(now) = self
            .hub
            .until(|state| host_links::moved_from(state, &listed))
            .await
        {
            listed = now;
            self.finish_git_carry();
            self.start_carries(&listed, &mut started);
        }
    }

    fn start_carries(
        self: &Arc<Self>,
        listed: &BTreeSet<String>,
        started: &mut BTreeSet<String>,
    ) {
        let carried = carried_record::carried_in(&locked(&self.values));
        let waiting = listed.iter().filter(|host| !carried.contains(*host));
        let fresh: Vec<String> = waiting
            .filter(|host| !started.contains(*host))
            .cloned()
            .collect();
        for host in fresh {
            started.insert(host.clone());
            self.handle.spawn(Arc::clone(self).carry_to(host));
        }
    }

    async fn carry_to(
        self: Arc<Self>,
        host: String,
    ) {
        self.hub
            .until(|state| host_links::settled(state, &host))
            .await;
        let Some(client) = self.hub.read(|state| host_links::client_of(state, &host)) else {
            return;
        };
        let put = self.put_git_settings(&client).await;
        let Err(refusal) = put else {
            return self.record_carried(&host);
        };
        tracing::warn!(%host, %refusal, "the old git settings stay for the next launch");
    }

    async fn put_git_settings(
        &self,
        client: &daemonapi::Client,
    ) -> daemonapi::Result<()> {
        let held = carried_record::old_settings(&locked(&self.values));
        let calls = held.into_iter().map(put_of);
        for call in calls {
            client.send(call).await?;
        }
        Ok(())
    }

    fn record_carried(
        &self,
        host: &str,
    ) {
        self.edit_saved(None, |values| carried_record::add_carried(values, host));
        self.finish_git_carry();
    }

    fn finish_git_carry(&self) {
        let listed = self.hub.read(host_links::listed_hosts);
        self.edit_saved(None, |values| {
            carried_record::forget_once_carried(values, &listed);
        });
    }
}

fn put_of((key, value): (&str, Value)) -> Call {
    let command = Command::PutSetting {
        key: format!("git.{key}"),
        value: to_json(&value),
        space: None,
    };
    command.call(&daemonapi::Uuid::random().to_string())
}

#[cfg(test)]
mod tests {
    use std::path::Path;
    use std::sync::Arc;

    use daemonapi::FakeDaemon;
    use serde_json::{Value, json};

    use crate::model::live::{HostSlot, LinkState};
    use crate::test_support::{Route, SETTINGS_PATH, SettingsRig, box_slot};

    const BADGES: &str = "/v1/settings/git.compactGitStatusBadges";
    const TREE: &str = "/v1/settings/git.showGitStatusInFileTree";
    const TAKES_BADGES: Route = ("PUT", BADGES, "{}");
    const TAKES_TREE: Route = ("PUT", TREE, "{}");
    const OLD: &str =
        r#"{"compactGitStatusBadges":true,"showGitStatusInFileTree":false,"themeMode":"dark"}"#;
    const REFUSAL: &str = r#"{"success":false,"error":"wrong type"}"#;

    type Sent = Vec<(String, Option<Value>)>;

    fn takes_both() -> Arc<FakeDaemon> {
        let daemon = FakeDaemon::shared();
        daemon.ok("PUT", BADGES, "{}");
        daemon.ok("PUT", TREE, "{}");
        daemon
    }

    fn box_on(
        daemon: &Arc<FakeDaemon>,
        link: LinkState,
    ) -> HostSlot {
        let mut slot = box_slot(Arc::<FakeDaemon>::clone(daemon));
        slot.link = link;
        slot
    }

    fn launch(
        stored: &str,
        hosts: Vec<HostSlot>,
    ) -> SettingsRig {
        SettingsRig::open_seeded(
            (LinkState::Live, &[TAKES_BADGES, TAKES_TREE]),
            (Some(stored), hosts),
        )
    }

    fn written(daemon: &FakeDaemon) -> Sent {
        let seen = daemon.seen().into_iter();
        seen.filter(|call| call.method == "PUT")
            .map(|call| (call.path, call.body))
            .collect()
    }

    async fn heard(
        daemon: &FakeDaemon,
        path: &str,
    ) {
        while !daemon.seen().iter().any(|call| call.path == path) {
            tokio::task::yield_now().await;
        }
    }

    fn saved(rig: &SettingsRig) -> Value {
        rig.core.flush();
        let text = rig.files.text(Path::new(SETTINGS_PATH)).unwrap();
        serde_json::from_str(&text).unwrap()
    }

    async fn saved_until(
        rig: &SettingsRig,
        wanted: &Value,
    ) {
        while saved(rig) != *wanted {
            tokio::task::yield_now().await;
        }
    }

    fn both_values() -> Sent {
        vec![
            (BADGES.to_owned(), Some(json!({"value": true}))),
            (TREE.to_owned(), Some(json!({"value": false}))),
        ]
    }

    fn recorded(hosts: &[&str]) -> Value {
        json!({"compactGitStatusBadges": true, "showGitStatusInFileTree": false,
            "themeMode": "dark", "gitSettingsCarriedHosts": hosts})
    }

    fn carried() -> Value {
        json!({"themeMode": "dark"})
    }

    fn go_live(
        rig: &SettingsRig,
        host: &str,
    ) {
        rig.core.hub.edit(|state| state.link(host, LinkState::Live));
    }

    async fn the_old_keys_stay_until_every_host_has_taken_both() {
        let far = takes_both();
        let rig = launch(OLD, vec![box_on(&far, LinkState::Connecting)]);
        saved_until(&rig, &recorded(&["local"])).await;
        assert_eq!(written(&far), Vec::new());
        go_live(&rig, "box");
        saved_until(&rig, &carried()).await;
        assert_eq!(written(&rig.daemon), both_values());
        assert_eq!(written(&far), both_values());
    }

    async fn a_refused_write_records_nothing_for_its_host() {
        let far = takes_both();
        far.answer(("PUT", TREE), 422, REFUSAL);
        let rig = launch(OLD, vec![box_on(&far, LinkState::Connecting)]);
        saved_until(&rig, &recorded(&["local"])).await;
        go_live(&rig, "box");
        heard(&far, TREE).await;
        tokio::task::yield_now().await;
        assert_eq!(saved(&rig), recorded(&["local"]));
    }

    async fn a_recorded_host_is_not_written_again() {
        let far = takes_both();
        let stored = recorded(&["local"]).to_string();
        let rig = launch(&stored, vec![box_on(&far, LinkState::Live)]);
        saved_until(&rig, &carried()).await;
        assert_eq!(written(&rig.daemon), Vec::new());
        assert_eq!(written(&far), both_values());
    }

    async fn a_host_paired_while_the_keys_are_still_held_is_carried_too() {
        let far = takes_both();
        let rig = SettingsRig::open_seeded(
            (LinkState::Connecting, &[TAKES_BADGES, TAKES_TREE]),
            (Some(OLD), Vec::new()),
        );
        rig.pair_box(Arc::<FakeDaemon>::clone(&far));
        saved_until(&rig, &recorded(&["box"])).await;
        go_live(&rig, "local");
        saved_until(&rig, &carried()).await;
        assert_eq!(written(&far), both_values());
    }

    async fn only_the_key_that_is_there_is_carried() {
        let rig = launch(r#"{"showGitStatusInFileTree":false}"#, Vec::new());
        saved_until(&rig, &json!({})).await;
        let tree = (TREE.to_owned(), Some(json!({"value": false})));
        assert_eq!(written(&rig.daemon), [tree]);
    }

    async fn settings_with_no_old_key_send_and_write_nothing() {
        let stored = r#"{"themeMode":"dark"}"#;
        let files_before = stored.to_owned();
        let rig = launch(stored, Vec::new());
        tokio::task::yield_now().await;
        rig.core.flush();
        assert_eq!(written(&rig.daemon), Vec::new());
        assert_eq!(rig.files.text(Path::new(SETTINGS_PATH)), Some(files_before));
    }

    type Case = fn() -> std::pin::Pin<Box<dyn Future<Output = ()>>>;

    const CASES: [Case; 6] = [
        || Box::pin(the_old_keys_stay_until_every_host_has_taken_both()),
        || Box::pin(a_refused_write_records_nothing_for_its_host()),
        || Box::pin(a_recorded_host_is_not_written_again()),
        || Box::pin(a_host_paired_while_the_keys_are_still_held_is_carried_too()),
        || Box::pin(only_the_key_that_is_there_is_carried()),
        || Box::pin(settings_with_no_old_key_send_and_write_nothing()),
    ];

    const DEADLINE: std::time::Duration = std::time::Duration::from_secs(5);

    async fn run_all() {
        for case in CASES {
            let ended = tokio::time::timeout(DEADLINE, case()).await;
            assert!(ended.is_ok(), "a case never saw what it waits for");
        }
    }

    #[tokio::test]
    async fn the_two_old_git_settings_are_carried_into_each_hosts_daemon_once() {
        run_all().await;
    }
}
