use crate::extensions::invocation::commands::dispatch::command::Command;
use crate::extensions::runtime::follow::change_feed::change::Change;
use crate::extensions::runtime::host::host_extensions::HostExtensions;

impl HostExtensions {
    pub(super) async fn hear_anew(
        &self,
        command: &Command,
    ) {
        let Some(id) = self.changed_by(command) else {
            return;
        };
        if let Err(error) = self.hear(Change { id }).await {
            tracing::warn!(%error, "an extension is read again with the next connection");
        }
    }

    fn changed_by(
        &self,
        command: &Command,
    ) -> Option<String> {
        let Command::PutSetting { key, .. } = command else {
            return command.extension().map(str::to_owned);
        };
        let mut rows = self.rows().into_iter();
        let owner = rows.find(|row| row.settings.iter().any(|held| held.key == *key));
        owner.map(|row| row.id)
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use daemonapi::{Client, FakeDaemon};
    use protocol::{DaemonTransport, HostId};
    use serde_json::{Value, json};

    use super::*;
    use crate::extensions::runtime::follow::change_feed::changed::Changed;

    const RECORDS: &str = r#"{"extensions":[{"id":"git","desired":"enabled","state":"running"},{"id":"dw","desired":"enabled","state":"running","settings":[{"key":"dw.wide","type":"boolean","default":false,"scope":"global"}]}],"safeMode":{"active":false,"blamed":[]}}"#;
    const READS: [(&str, &str); 4] = [
        ("/v1/extensions/contributions", r#"{"extensions":[]}"#),
        ("/v1/extensions", RECORDS),
        ("/v1/permissions", "[]"),
        ("/v1/settings", "[]"),
    ];
    const LOST: u16 = 502;

    fn serving() -> Arc<FakeDaemon> {
        let daemon = FakeDaemon::shared();
        for (path, answer) in READS {
            daemon.ok("GET", path, answer);
        }
        daemon
    }

    async fn wide_after_a_lost_answer(held: &str) -> Option<Value> {
        let daemon = serving();
        daemon.proxied(("PUT", "/v1/settings/dw.wide"), LOST, protocol::ANSWER_LOST);
        let transport: Arc<dyn DaemonTransport> = Arc::<FakeDaemon>::clone(&daemon);
        let client = Client::new(transport, HostId::new("local").unwrap());
        let extensions = HostExtensions::new(client, Changed::new(|_| ()));
        extensions.connect().await.unwrap();
        daemon.ok("GET", "/v1/settings", held);
        let put = Command::PutSetting {
            key: "dw.wide".into(),
            value: json!(true),
            space: None,
        };
        assert_eq!(extensions.run(put).await.unwrap(), None);
        extensions.setting("dw.wide", None)
    }

    #[tokio::test]
    async fn a_setting_whose_answer_was_lost_is_read_from_its_extension_again() {
        let done = r#"[{"key":"dw.wide","value":"true"}]"#;
        assert_eq!(wide_after_a_lost_answer(done).await, Some(json!(true)));
        assert_eq!(wide_after_a_lost_answer("[]").await, None);
    }
}
