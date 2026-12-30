use std::sync::{Mutex, MutexGuard, PoisonError};

use daemonapi::{Client, Uuid};
use serde_json::Value;

use crate::error::{Error, Result};
use crate::extensions::declaration::views::entry_view::EntryView;
use crate::extensions::declaration::views::row::Row;
use crate::extensions::invocation::commands::dispatch::command::Command;
use crate::extensions::runtime::follow::change_feed::change::Change;
use crate::extensions::runtime::follow::change_feed::changed::Changed;
use crate::extensions::runtime::follow::handshake::reception::Reception;
use crate::extensions::runtime::follow::handshake::snapshot::Snapshot;
use crate::extensions::runtime::lifecycle::registry::Registry;

#[derive(Debug)]
pub struct HostExtensions {
    client: Client,
    registry: Mutex<Registry>,
    changed: Changed,
    reading: tokio::sync::Mutex<()>,
}

impl HostExtensions {
    pub fn new(
        client: Client,
        changed: Changed,
    ) -> Self {
        Self {
            client,
            registry: Mutex::default(),
            changed,
            reading: tokio::sync::Mutex::default(),
        }
    }

    pub(in crate::model::extensions) fn held(&self) -> MutexGuard<'_, Registry> {
        self.registry.lock().unwrap_or_else(PoisonError::into_inner)
    }

    pub async fn connect(&self) -> Result<()> {
        let _turn = self.reading.lock().await;
        self.held().read_again();
        let snapshot = Snapshot::read(&self.client).await?;
        let wanted = self.held().load(snapshot);
        for id in wanted {
            self.refetch(&id).await?;
        }
        self.changed.hear(&self.entries());
        Ok(())
    }

    pub async fn hear(
        &self,
        change: Change,
    ) -> Result<()> {
        let _turn = self.reading.lock().await;
        let reception = self.held().hear(change);
        match reception {
            Reception::Refetch(id) => self.refetch(&id).await,
            Reception::Held => Ok(()),
        }
    }

    async fn refetch(
        &self,
        id: &str,
    ) -> Result<()> {
        let snapshot = Snapshot::read(&self.client).await?;
        self.held().refetched(id, snapshot);
        self.changed.hear(&self.entries());
        Ok(())
    }

    pub async fn run(
        &self,
        command: Command,
    ) -> Result<Option<String>> {
        let undo = self.held().flip(&command);
        self.changed.hear(&self.entries());
        let call = command.call(&Uuid::random().to_string());
        let refusal = match self.client.send(call).await {
            Ok(answer) => {
                return Ok(answer
                    .get("notice")
                    .and_then(Value::as_str)
                    .map(str::to_owned));
            },
            Err(refusal) => refusal,
        };
        let error = Error::from(refusal);
        self.held().fail(&command, (undo, error.reason()));
        self.note_outdated(&command, &error).await;
        self.changed.hear(&self.entries());
        Err(error)
    }

    pub fn rows(&self) -> Vec<Row> {
        self.held().rows()
    }

    pub fn entries(&self) -> Vec<EntryView> {
        self.held().entries()
    }

    pub fn needs_attention(&self) -> bool {
        self.rows().iter().any(Row::needs_attention)
    }

    pub fn setting(
        &self,
        key: &str,
        space: Option<&str>,
    ) -> Option<Value> {
        self.held().setting(key, space)
    }

    pub fn blamed(&self) -> Vec<String> {
        self.held().blamed()
    }

    pub fn safe_mode_active(&self) -> bool {
        self.held().safe_mode_active()
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;
    use std::sync::atomic::{AtomicUsize, Ordering};

    use daemonapi::FakeDaemon;
    use protocol::{DaemonTransport, HostId};
    use serde_json::json;
    use settings::ReviewPurpose;

    use super::*;
    use crate::test_support::SlowDaemon;

    const CONTRIBUTIONS: &str =
        r#"{"extensions":[{"id":"git","name":"Git","ideTabs":[{"id":"review"}]}]}"#;
    const RECORDS: &str = concat!(
        r#"{"extensions":["#,
        r#"{"id":"git","desired":"enabled","state":"running","version":"1.0.0"},"#,
        r#"{"id":"dw","desired":"disabled","state":"off","version":"0.9.0","stagedVersion":"0.9.1"}"#,
        r#"],"safeMode":{"active":true,"blamed":["dw"]}}"#,
    );
    const SETTINGS: &str = r#"[{"key":"git.compactGitStatusBadges","value":"false"}]"#;
    const GRANTS: &str = r#"[
        {"extension":"git","capability":"process:git","state":"approved","basis":"install"},
        {"extension":"dw","capability":"agents:start","state":"needs-approval"}
    ]"#;

    fn rig() -> (HostExtensions, Arc<FakeDaemon>) {
        let daemon = FakeDaemon::shared();
        daemon.ok("GET", "/v1/extensions/contributions", CONTRIBUTIONS);
        daemon.ok("GET", "/v1/extensions", RECORDS);
        daemon.ok("GET", "/v1/permissions", GRANTS);
        daemon.ok("GET", "/v1/settings", SETTINGS);
        let transport: Arc<dyn DaemonTransport> = Arc::<FakeDaemon>::clone(&daemon);
        let client = Client::new(transport, HostId::new("local").unwrap());
        (HostExtensions::new(client, Changed::new(|_| ())), daemon)
    }

    async fn connected() -> (HostExtensions, Arc<FakeDaemon>) {
        let (extensions, daemon) = rig();
        extensions.connect().await.unwrap();
        (extensions, daemon)
    }

    fn row(
        extensions: &HostExtensions,
        id: &str,
    ) -> Row {
        extensions
            .rows()
            .into_iter()
            .find(|row| row.id == id)
            .unwrap()
    }

    async fn hear_all(
        extensions: &HostExtensions,
        cases: &[&str],
    ) {
        for id in cases {
            extensions.hear(change(id)).await.unwrap();
        }
    }

    fn change(id: &str) -> Change {
        Change { id: id.to_owned() }
    }

    async fn run_all(
        extensions: &HostExtensions,
        commands: impl IntoIterator<Item = Command>,
    ) {
        for command in commands {
            extensions.run(command).await.unwrap();
        }
    }

    fn is_operation_id(header: &(String, String)) -> bool {
        header.0 == "idempotency-key"
    }

    fn reads_of(
        daemon: &FakeDaemon,
        path: &str,
    ) -> usize {
        daemon
            .seen()
            .iter()
            .filter(|seen| seen.method == "GET" && seen.path == path)
            .count()
    }

    #[tokio::test]
    async fn connecting_reads_the_whole_registry_in_the_registrys_order() {
        let (extensions, _) = connected().await;
        let ids: Vec<_> = extensions.rows().into_iter().map(|row| row.id).collect();
        assert_eq!(ids, ["git", "dw"]);
        assert_eq!(extensions.entries().len(), 1);
        assert_eq!(row(&extensions, "git").name, "Git");
        assert_eq!(row(&extensions, "dw").name, "dw");
    }

    #[tokio::test]
    async fn the_pages_see_the_dot_the_waiting_update_and_the_blame() {
        let (extensions, _) = connected().await;
        assert!(extensions.needs_attention());
        let dw = row(&extensions, "dw");
        assert!(dw.unreviewed && dw.update.is_waiting());
        assert!(!row(&extensions, "git").needs_attention());
        assert_eq!(extensions.blamed(), ["dw"]);
        assert!(extensions.safe_mode_active());
    }

    #[tokio::test]
    async fn a_read_waits_for_the_one_on_its_way_so_an_older_one_never_lands_last() {
        let daemon = rig().1;
        let slow = SlowDaemon::holding(Arc::clone(&daemon), "/v1/settings");
        let transport: Arc<dyn DaemonTransport> = Arc::<SlowDaemon>::clone(&slow);
        let client = Client::new(transport, HostId::new("local").unwrap());
        let extensions = Arc::new(HostExtensions::new(client, Changed::new(|_| ())));
        let first = tokio::spawn(connect(Arc::clone(&extensions)));
        slow.until_asked().await;
        let second = tokio::spawn(connect(Arc::clone(&extensions)));
        tokio::task::yield_now().await;
        assert_eq!(reads_of(&daemon, "/v1/extensions/contributions"), 1);
        slow.release();
        first.await.unwrap();
        slow.until_asked().await;
        slow.release();
        second.await.unwrap();
        assert_eq!(reads_of(&daemon, "/v1/extensions/contributions"), 2);
    }

    async fn connect(extensions: Arc<HostExtensions>) {
        extensions.connect().await.unwrap();
    }

    #[tokio::test]
    async fn every_change_refetches_the_registry() {
        let (extensions, daemon) = connected().await;
        let fresh =
            r#"{"extensions":[{"id":"git","name":"Git 2"},{"id":"dw","name":"Workflows"}]}"#;
        daemon.ok("GET", "/v1/extensions/contributions", fresh);
        let cases = ["git", "git", "git"];
        hear_all(&extensions, &cases).await;
        assert_eq!(reads_of(&daemon, "/v1/extensions/contributions"), 4);
        assert_eq!(row(&extensions, "git").name, "Git 2");
        assert_eq!(
            row(&extensions, "dw").name,
            "dw",
            "only the changed extension's entry is applied"
        );
    }

    #[tokio::test]
    async fn a_removed_entry_leaves_the_registry_on_its_change() {
        let (extensions, daemon) = connected().await;
        daemon.ok(
            "GET",
            "/v1/extensions/contributions",
            r#"{"extensions":[]}"#,
        );
        extensions.hear(change("git")).await.unwrap();
        assert_eq!(extensions.entries().len(), 0);
    }

    #[tokio::test]
    async fn changes_heard_before_the_first_read_apply_after_it() {
        let (extensions, daemon) = rig();
        extensions.hear(change("git")).await.unwrap();
        assert_eq!(reads_of(&daemon, "/v1/extensions"), 0);
        extensions.connect().await.unwrap();
        assert_eq!(reads_of(&daemon, "/v1/extensions/contributions"), 2);
    }

    #[tokio::test]
    async fn a_setting_the_daemon_holds_is_readable_after_connecting() {
        let (extensions, _) = connected().await;
        assert_eq!(
            extensions.setting("git.compactGitStatusBadges", None),
            Some(json!(false))
        );
    }

    #[tokio::test]
    async fn a_refetch_leaves_another_extensions_pending_flip_alone() {
        let (extensions, daemon) = connected().await;
        daemon.ok("POST", "/v1/extensions/dw/enable", r#""dw""#);
        extensions
            .run(Command::Enable {
                extension: "dw".to_owned(),
                reviewed: String::new(),
            })
            .await
            .unwrap();
        daemon.ok(
            "GET",
            "/v1/extensions/contributions",
            r#"{"extensions":[]}"#,
        );
        extensions.hear(change("git")).await.unwrap();
        let dw = row(&extensions, "dw");
        assert!(dw.enabled());
        assert_eq!(dw.grants.len(), 1);
    }

    #[tokio::test]
    async fn a_command_flips_at_once_and_posts_with_an_operation_id() {
        let (extensions, daemon) = connected().await;
        daemon.ok("POST", "/v1/extensions/dw/enable", r#""dw""#);
        extensions
            .run(Command::Enable {
                extension: "dw".to_owned(),
                reviewed: String::new(),
            })
            .await
            .unwrap();
        assert!(row(&extensions, "dw").enabled());
        let posted: Vec<_> = daemon
            .seen()
            .into_iter()
            .filter(|seen| seen.method == "POST")
            .collect();
        assert_eq!(posted.len(), 1);
        let headers = posted.first().map(|seen| seen.headers.clone());
        let key = headers
            .unwrap_or_default()
            .into_iter()
            .find(is_operation_id);
        assert!(key.is_some_and(|(_, value)| !value.is_empty()));
    }

    fn counting(heard: &Arc<AtomicUsize>) -> Changed {
        let counter = Arc::clone(heard);
        Changed::new(move |_| {
            counter.fetch_add(1, Ordering::SeqCst);
        })
    }

    #[tokio::test]
    async fn a_switch_announces_its_flip_and_a_refusal_announces_the_return() {
        let (extensions, daemon) = rig();
        let heard = Arc::new(AtomicUsize::new(0));
        let extensions = HostExtensions {
            changed: counting(&heard),
            ..extensions
        };
        extensions.connect().await.unwrap();
        let after_connect = heard.load(Ordering::SeqCst);
        daemon.ok("POST", "/v1/extensions/dw/enable", r#""dw""#);
        extensions
            .run(Command::Enable {
                extension: "dw".to_owned(),
                reviewed: String::new(),
            })
            .await
            .unwrap();
        assert_eq!(heard.load(Ordering::SeqCst), after_connect + 1);
        daemon.answer(
            ("POST", "/v1/extensions/dw/disable"),
            409,
            r#"{"success":false,"error":"busy"}"#,
        );
        assert!(
            extensions
                .run(Command::Disable("dw".to_owned()))
                .await
                .is_err()
        );
        assert_eq!(heard.load(Ordering::SeqCst), after_connect + 3);
    }

    #[tokio::test]
    async fn a_refused_switch_returns_with_the_reason_and_the_next_try_clears_it() {
        let (extensions, daemon) = connected().await;
        daemon.answer(
            ("POST", "/v1/extensions/dw/enable"),
            409,
            r#"{"success":false,"error":"needs a newer Crowbar"}"#,
        );
        let refused = extensions
            .run(Command::Enable {
                extension: "dw".to_owned(),
                reviewed: String::new(),
            })
            .await;
        assert!(refused.is_err());
        let dw = row(&extensions, "dw");
        assert!(!dw.enabled());
        assert_eq!(dw.last_error.as_deref(), Some("needs a newer Crowbar"));
        daemon.ok("POST", "/v1/extensions/dw/enable", r#""dw""#);
        extensions
            .run(Command::Enable {
                extension: "dw".to_owned(),
                reviewed: String::new(),
            })
            .await
            .unwrap();
        assert_eq!(row(&extensions, "dw").last_error, None);
    }

    const CHANGED_SINCE: &str =
        r#"{"success":false,"error":"it asks for something else now","code":"conflict"}"#;

    fn listing(review: &str) -> String {
        RECORDS.replace(
            r#""state":"off","#,
            &format!(r#""state":"off","review":"{review}","#),
        )
    }

    async fn refused_after_seeing(review: &str) -> Option<String> {
        let (extensions, daemon) = rig();
        daemon.ok("GET", "/v1/extensions", &listing("d1"));
        extensions.connect().await.unwrap();
        daemon.ok("GET", "/v1/extensions", &listing(review));
        daemon.answer(("POST", "/v1/extensions/dw/enable"), 409, CHANGED_SINCE);
        let enable = Command::Enable {
            extension: "dw".to_owned(),
            reviewed: "d1".to_owned(),
        };
        assert!(extensions.run(enable).await.is_err());
        let asked = extensions.review("dw", ReviewPurpose::TurnOn, None);
        asked.and_then(|review| review.refused_answer)
    }

    #[tokio::test]
    async fn an_answer_is_outdated_only_when_what_is_asked_for_changed_under_it() {
        let changed = refused_after_seeing("d2").await;
        assert_eq!(changed.as_deref(), Some("d1"));
        assert_eq!(refused_after_seeing("d1").await, None);
    }

    #[tokio::test]
    async fn every_other_command_flips_its_own_state() {
        let (extensions, daemon) = connected().await;
        daemon.ok("POST", "/v1/extensions/git/disable", r#""git""#);
        daemon.ok("DELETE", "/v1/extensions/dw", r#""dw""#);
        let commands = [
            Command::Disable("git".to_owned()),
            Command::Uninstall("dw".to_owned()),
        ];
        run_all(&extensions, commands).await;
        assert!(!row_ids(&extensions).contains(&"dw".to_owned()));
        let git = row(&extensions, "git");
        assert!(!git.enabled());
    }

    fn row_ids(extensions: &HostExtensions) -> Vec<String> {
        extensions.rows().into_iter().map(|row| row.id).collect()
    }

    #[tokio::test]
    async fn a_restart_shows_idle_at_once_and_a_refusal_puts_the_crash_back() {
        let (extensions, daemon) = rig();
        let crashed = RECORDS.replace(r#""state":"running""#, r#""state":"crashed""#);
        daemon.ok("GET", "/v1/extensions", &crashed);
        extensions.connect().await.unwrap();
        daemon.answer(
            ("POST", "/v1/extensions/git/restart"),
            500,
            r#"{"success":false,"error":"busy"}"#,
        );
        let refused = extensions.run(Command::Restart("git".to_owned())).await;
        assert!(refused.is_err());
        let git = row(&extensions, "git");
        assert_eq!(
            git.state,
            crate::extensions::runtime::lifecycle::state::run_state::RunState::Crashed
        );
        assert_eq!(git.last_error.as_deref(), Some("busy"));
    }

    #[tokio::test]
    async fn a_setting_shows_its_value_at_once_and_a_refusal_restores_the_one_before() {
        let (extensions, daemon) = connected().await;
        let put = |value| Command::PutSetting {
            key: "git.compactGitStatusBadges".to_owned(),
            value,
            space: None,
        };
        let path = "/v1/settings/git.compactGitStatusBadges";
        daemon.ok("PUT", path, r"{}");
        extensions.run(put(json!(true))).await.unwrap();
        daemon.answer(
            ("PUT", path),
            422,
            r#"{"success":false,"error":"wrong type"}"#,
        );
        assert!(extensions.run(put(json!("x"))).await.is_err());
        let held = extensions.setting("git.compactGitStatusBadges", None);
        assert_eq!(held, Some(json!(true)));
    }
}
