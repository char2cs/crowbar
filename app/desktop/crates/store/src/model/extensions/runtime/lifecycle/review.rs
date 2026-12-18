use settings::{Review, ReviewAsk, ReviewTool};

use crate::extensions::declaration::permissions::add_sentence::add_sentence;
use crate::extensions::declaration::permissions::grant_state::GrantState;
use crate::extensions::declaration::permissions::grant_view::GrantView;
use crate::extensions::declaration::permissions::permission_label::permission_label;
use crate::extensions::declaration::permissions::permission_sentence::permission_sentence;
use crate::extensions::declaration::views::row::Row;
use crate::extensions::declaration::views::settings_page::record_view::RecordView;
use crate::extensions::runtime::host::host_extensions::HostExtensions;
use crate::extensions::runtime::lifecycle::registry::Registry;

const MCP: &str = "mcp";

impl HostExtensions {
    pub fn review(
        &self,
        id: &str,
        host: Option<&str>,
    ) -> Option<Review> {
        self.held().review(id, host)
    }
}

impl Registry {
    pub(crate) fn review(
        &self,
        id: &str,
        host: Option<&str>,
    ) -> Option<Review> {
        let row = self.rows().into_iter().find(|row| row.id == id)?;
        let record = self.records.iter().find(|record| record.id == id)?;
        Some(Review {
            asks: asks(&row, record, host),
            tools: tools(record),
            adds: record.adds.iter().map(add_sentence).collect(),
            name: row.name,
            version: row.version,
            author: row.author,
            host: host.map(str::to_owned),
        })
    }
}

fn tools(record: &RecordView) -> Vec<ReviewTool> {
    record
        .tools
        .iter()
        .map(|tool| ReviewTool {
            name: tool.name.clone(),
            description: tool.description.clone(),
        })
        .collect()
}

fn asks(
    row: &Row,
    record: &RecordView,
    host: Option<&str>,
) -> Vec<ReviewAsk> {
    row.grants
        .iter()
        .filter(|grant| is_new(row, grant))
        .map(|grant| ReviewAsk {
            label: label(grant, record),
            sentence: permission_sentence(&grant.capability, &row.name, host),
        })
        .collect()
}

fn is_new(
    row: &Row,
    grant: &GrantView,
) -> bool {
    !row.update_waiting || grant.state == GrantState::NeedsApproval
}

fn label(
    grant: &GrantView,
    record: &RecordView,
) -> String {
    let label = permission_label(&grant.capability).to_lowercase();
    if grant.capability != MCP || record.tools.is_empty() {
        return label;
    }
    let names: Vec<&str> = record.tools.iter().map(|tool| tool.name.as_str()).collect();
    format!("{label}: {}", names.join(", "))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::extensions::runtime::follow::handshake::snapshot::Snapshot;

    fn registry(
        records: &str,
        grants: &str,
    ) -> Registry {
        let mut registry = Registry::default();
        registry.load(Snapshot {
            contributions: serde_json::from_str(
                r#"{"extensions":[{"id":"dw","name":"Workflows"}]}"#,
            )
            .unwrap(),
            records: serde_json::from_str(records).unwrap(),
            safe_mode:
                crate::extensions::declaration::views::settings_page::safe_mode_view::SafeModeView::default(),
            grants: serde_json::from_str(grants).unwrap(),
            settings: Vec::new(),
        });
        registry
    }

    const OFF: &str = r#"[{"id":"dw","desired":"disabled","state":"off","version":"1.2.0","author":"Ada","adds":[{"kind":"ide-tab","title":"Workflows"}],"tools":[{"name":"run","description":"Run one"},{"name":"stop","description":"Stop one"}]}]"#;
    const WAITING: &str = r#"[{"id":"dw","desired":"disabled","state":"off","version":"1.2.0","author":"Ada","stagedVersion":"1.3.0","tools":[{"name":"run"},{"name":"stop"}]}]"#;
    const GRANTS: &str = r#"[
        {"extension":"dw","capability":"process:git","state":"needs-approval"},
        {"extension":"dw","capability":"mcp","state":"needs-approval"},
        {"extension":"dw","capability":"net:github.com","state":"approved"}
    ]"#;

    fn asked(review: &Review) -> Vec<&str> {
        review.asks.iter().map(|ask| ask.label.as_str()).collect()
    }

    #[test]
    fn each_review_lists_the_permissions_that_are_new_to_it() {
        let fresh = vec![
            "run git",
            "give agents its tools: run, stop",
            "connect to github.com",
        ];
        let update = vec!["run git", "give agents its tools: run, stop"];
        let cases = [
            ("a new extension", OFF, "dw", Some(fresh)),
            ("an update", WAITING, "dw", Some(update)),
            ("an unknown extension", OFF, "gone", None),
        ];
        for (what, records, id, expected) in cases {
            let review = registry(records, GRANTS).review(id, None);
            let listed = review.as_ref().map(asked);
            assert_eq!(listed, expected, "{what}");
        }
    }

    #[test]
    fn review_carries_the_declared_identity_additions_tools_and_the_remote_host() {
        let review = registry(OFF, GRANTS)
            .review("dw", Some("build-box"))
            .unwrap();
        let identity = (&review.name, &review.version, &review.author, &review.host);
        let named = (
            &"Workflows".to_owned(),
            &"1.2.0".to_owned(),
            &"Ada".to_owned(),
            &Some("build-box".to_owned()),
        );
        assert_eq!(identity, named);
        assert_eq!(review.adds, ["A Workflows tab"]);
        let tools: Vec<(&str, &str)> = review
            .tools
            .iter()
            .map(|tool| (tool.name.as_str(), tool.description.as_str()))
            .collect();
        assert_eq!(tools, [("run", "Run one"), ("stop", "Stop one")]);
        assert_eq!(
            review.asks[0].sentence,
            "Workflows wants to run git on build-box. This lets Workflows run any command and read any file as you."
        );
    }
}
