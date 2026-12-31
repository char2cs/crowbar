use std::sync::Arc;

use daemonapi::FakeDaemon;

use crate::extensions::{ModalDecl, ModalOpening};
use crate::model::live::{HostSpec, State};

const GET: &str = "GET";

const CONTRIBUTIONS: &str = concat!(
    r#"{"extensions":[{"id":"git","name":"Git","modals":["#,
    r#"{"id":"discard","title":"Discard","entry":"ui/discard.html","size":"small","params":["folder"]}],"#,
    r#""actions":["#,
    r#"{"id":"git.discard","surface":"row","placement":"hover","opens":{"modal":"discard","onClose":"git.discard-done","when":"work-at-risk"}},"#,
    r#"{"id":"git.discard-now","surface":"row","placement":"menu","opens":{"modal":"discard"}},"#,
    r#"{"id":"git.delete","surface":"row","placement":"menu","opens":{"modal":"gone"}},"#,
    r#"{"id":"git.import","surface":"row","placement":"hover","opens":{"newThread":{"mode":"import"}}},"#,
    r#"{"id":"git.clone","surface":"row","placement":"hover","opens":{"newThread":{"mode":"clone"}}},"#,
    r#"{"id":"git.plain","surface":"row","placement":"hover"},"#,
    r#"{"id":"git.retry","surface":"row","placement":"hover","on":"stated","label":"Retry","retry":true},"#,
    r#"{"id":"git.review","surface":"row","placement":"hover","opens":{"ideTab":"review"},"hold":true},"#,
    r#"{"id":"git.changes","surface":"row","placement":"menu","opens":{"sidebar":"changes"}},"#,
    r#"{"id":"git.prune","surface":"row","placement":"menu","hold":true},"#,
    r#"{"id":"git.wipe","surface":"row","placement":"menu","hold":true,"opens":{}},"#,
    r#"{"id":"git.ask","surface":"row","placement":"menu","hold":true,"opens":{"modal":"discard"}},"#,
    r#"{"id":"git.bring","surface":"row","placement":"menu","hold":true,"opens":{"newThread":{"mode":"import"}}},"#,
    r#"{"id":"git.space-review","surface":"space","placement":"menu","opens":{"ideTab":"review"}},"#,
    r#"{"id":"git.space-changes","surface":"space","placement":"menu","opens":{"sidebar":"changes"}},"#,
    r#"{"id":"git.compose-review","surface":"composer.actions","opens":{"ideTab":"review"}},"#,
    r#"{"id":"git.compose-changes","surface":"composer.actions","opens":{"sidebar":"changes"}}"#,
    r#"]}]}"#,
);

pub(crate) async fn rig(
    status: &str,
    endpoint: Option<&str>,
) -> Result<(State, Arc<FakeDaemon>), crate::error::Error> {
    let (desired, run) = status.split_once(':').unwrap_or((status, "running"));
    let daemon = FakeDaemon::shared();
    daemon.ok(GET, "/v1/extensions/contributions", CONTRIBUTIONS);
    daemon.ok(
        GET,
        "/v1/extensions",
        &format!(
            r#"{{"extensions":[{{"id":"git","desired":"{desired}","state":"{run}","version":"1"}}],"safeMode":{{"active":false,"blamed":[]}}}}"#
        ),
    );
    daemon.ok(GET, "/v1/permissions", "[]");
    daemon.ok(GET, "/v1/settings", "[]");
    let client = daemonapi::Client::new(
        Arc::<FakeDaemon>::clone(&daemon),
        crate::test_support::local(),
    );
    let spec = HostSpec {
        id: "local".into(),
        name: "L".into(),
        endpoint: endpoint.map(str::to_owned),
    };
    let slot = crate::test_support::slot_on(spec, client);
    slot.extensions.connect().await?;
    let mut state = State::new(vec![slot]);
    for frame in crate::test_support::frames() {
        state.apply("local", frame);
    }
    Ok((state, daemon))
}

pub(crate) fn opening(
    on_close: Option<&str>,
    when: Option<&str>,
) -> ModalOpening {
    ModalOpening {
        host_id: "local".into(),
        host: None,
        extension: "git".into(),
        extension_name: "Git".into(),
        action: "git.discard".into(),
        modal: ModalDecl {
            id: "discard".into(),
            title: "Discard".into(),
            entry: "ui/discard.html".into(),
            size: "small".into(),
            params: Vec::new(),
        },
        on_close: on_close.map(str::to_owned),
        when: when.map(str::to_owned),
        params: Vec::new(),
        space: None,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    async fn hosts_of(endpoints: [Option<&str>; 2]) -> Vec<(bool, usize)> {
        let mut found = Vec::new();
        for endpoint in endpoints {
            let (state, _) = rig("enabled:running", endpoint).await.unwrap();
            let slot = &state.hosts[0];
            found.push((slot.spec.endpoint.is_some(), slot.extensions.rows().len()));
        }
        found
    }

    #[tokio::test]
    async fn the_rig_serves_git_on_a_local_or_a_remote_host() {
        let found = hosts_of([None, Some("https://devbox")]).await;
        assert_eq!(found, [(false, 1), (true, 1)]);
    }
}
