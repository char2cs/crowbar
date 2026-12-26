use sidebar::ReviewWait;

use crate::model::live::State;
use crate::model::sidebar::sidebar_view::SidebarView;

impl ReviewWait for SidebarView {
    fn awaits_review(&self) -> bool {
        self.hub.read(awaiting)
    }
}

fn awaiting(state: &State) -> bool {
    state
        .hosts
        .iter()
        .any(|slot| slot.extensions.needs_attention())
}

#[cfg(test)]
mod tests {
    use crate::model::live::Follower;
    use std::sync::Arc;

    use daemonapi::FakeDaemon;
    use protocol::DaemonTransport;
    use sidebar::ReviewWait as _;

    use crate::model::live::{HostSpec, Hub, State};
    use crate::model::sidebar::sidebar_view::SidebarView;
    use crate::test_support::{local, slot_on};

    async fn view_of(records: &str) -> SidebarView {
        let daemon = FakeDaemon::shared();
        daemon.ok(
            "GET",
            "/v1/extensions/contributions",
            r#"{"extensions":[]}"#,
        );
        let listed = format!(r#"{{"extensions":{records},"safeMode":{{"active":false}}}}"#);
        daemon.ok("GET", "/v1/extensions", &listed);
        daemon.ok("GET", "/v1/permissions", GRANTS);
        daemon.ok("GET", "/v1/settings", "[]");
        let transport: Arc<dyn DaemonTransport> = Arc::<FakeDaemon>::clone(&daemon);
        let client = daemonapi::Client::new(transport, local());
        let spec = HostSpec {
            id: "local".into(),
            name: "L".into(),
            endpoint: None,
        };
        let slot = slot_on(spec, client);
        let extensions = Arc::clone(&slot.extensions);
        extensions.connect().await.unwrap();
        SidebarView::new(
            Hub::new(State::new(vec![slot]), Arc::new(|| {})),
            (crate::model::live::SettingsSlot::default(), Follower::MAIN),
        )
    }

    const GRANTS: &str =
        r#"[{"extension":"dw","capability":"agents:start","state":"needs-approval"}]"#;

    async fn waits(records: &str) -> bool {
        view_of(records).await.awaits_review()
    }

    #[tokio::test]
    async fn the_gear_waits_only_while_an_extension_is_off_and_unreviewed_or_an_update_waits() {
        let off = r#"[{"id":"dw","desired":"disabled","state":"off"}]"#;
        let on = r#"[{"id":"dw","desired":"enabled","state":"running"}]"#;
        let updating =
            r#"[{"id":"dw","desired":"enabled","state":"running","stagedVersion":"2.0.0"}]"#;
        let seen = [
            waits(off).await,
            waits(on).await,
            waits(updating).await,
            waits("[]").await,
        ];
        assert_eq!(seen, [true, false, true, false]);
    }
}
