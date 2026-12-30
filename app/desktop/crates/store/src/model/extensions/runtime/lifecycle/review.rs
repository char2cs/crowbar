use settings::{Review, ReviewAsk, ReviewPurpose, ReviewTool};

use crate::error::Error;
use crate::extensions::declaration::permissions::additions::additions;
use crate::extensions::declaration::permissions::permission_label::permission_label;
use crate::extensions::declaration::permissions::permission_sentence::permission_sentence;
use crate::extensions::declaration::views::placement::tool_view::ToolView;
use crate::extensions::declaration::views::row::Row;
use crate::extensions::declaration::views::settings_page::record_view::RecordView;
use crate::extensions::declaration::views::settings_page::staged_view::StagedView;
use crate::extensions::invocation::commands::dispatch::command::Command;
use crate::extensions::runtime::follow::change_feed::change::Change;
use crate::extensions::runtime::host::host_extensions::HostExtensions;
use crate::extensions::runtime::lifecycle::registry::Registry;

const MCP: &str = "mcp";

impl HostExtensions {
    pub fn review(
        &self,
        id: &str,
        purpose: ReviewPurpose,
        host: Option<&str>,
    ) -> Option<Review> {
        self.held().review(id, purpose, host)
    }
}

impl Registry {
    pub(crate) fn review(
        &self,
        id: &str,
        purpose: ReviewPurpose,
        host: Option<&str>,
    ) -> Option<Review> {
        let row = self.rows().into_iter().find(|row| row.id == id)?;
        let record = self.records.iter().find(|record| record.id == id)?;
        let review = version_asked((&row, record), purpose, host)?;
        let refused_answer = self.outdated.get(id).cloned();
        Some(Review {
            refused_answer,
            ..review
        })
    }
}

fn version_asked(
    (row, record): (&Row, &RecordView),
    purpose: ReviewPurpose,
    host: Option<&str>,
) -> Option<Review> {
    match purpose {
        ReviewPurpose::TurnOn => (!row.enabled()).then(|| turn_on(row, record, host)),
        ReviewPurpose::Update => {
            let staged = record.staged.as_ref().filter(|_| row.offers_update())?;
            Some(update(row, staged, host))
        },
    }
}

impl HostExtensions {
    pub(in crate::model::extensions) async fn note_outdated(
        &self,
        command: &Command,
        error: &Error,
    ) {
        let agreement = command.agreement().filter(|_| error.is_conflict());
        let Some((id, purpose, reviewed)) = agreement else {
            return;
        };
        if let Err(error) = self.hear(Change { id: id.to_owned() }).await {
            tracing::warn!(%error, "what was refused as outdated could not be read again");
            return;
        }
        self.held().note_outdated((id, purpose), reviewed);
    }
}

impl Registry {
    fn note_outdated(
        &mut self,
        (id, purpose): (&str, ReviewPurpose),
        reviewed: &str,
    ) {
        let record = self.records.iter().find(|record| record.id == id);
        let current = record.and_then(|record| match purpose {
            ReviewPurpose::TurnOn => Some(record.review.as_str()),
            ReviewPurpose::Update => record.staged.as_ref().map(|staged| staged.review.as_str()),
        });
        if current.is_some_and(|current| current != reviewed) {
            self.outdated.insert(id.to_owned(), reviewed.to_owned());
        }
    }
}

fn turn_on(
    row: &Row,
    record: &RecordView,
    host: Option<&str>,
) -> Review {
    let grants = row.grants.iter().map(|grant| grant.capability.as_str());
    Review {
        purpose: ReviewPurpose::TurnOn,
        asks: asks(grants, &record.tools, (&row.name, host)),
        tools: tools(&record.tools),
        adds: additions(&record.adds),
        commands: Vec::new(),
        reviewed: record.review.clone(),
        refused_answer: None,
        name: row.name.clone(),
        description: row.description.clone(),
        version: row.version.clone(),
        author: row.author.clone(),
        host: host.map(str::to_owned),
    }
}

fn update(
    row: &Row,
    staged: &StagedView,
    host: Option<&str>,
) -> Review {
    let grants = staged.grants.iter().map(String::as_str);
    Review {
        purpose: ReviewPurpose::Update,
        asks: asks(grants, &staged.tools, (&row.name, host)),
        tools: tools(&staged.tools),
        adds: additions(&staged.adds),
        commands: staged.templates.clone(),
        reviewed: staged.review.clone(),
        refused_answer: None,
        name: row.name.clone(),
        description: row.description.clone(),
        version: staged.version.clone(),
        author: row.author.clone(),
        host: host.map(str::to_owned),
    }
}

fn tools(declared: &[ToolView]) -> Vec<ReviewTool> {
    declared
        .iter()
        .map(|tool| ReviewTool {
            name: tool.name.clone(),
            description: tool.description.clone(),
        })
        .collect()
}

fn asks<'a>(
    capabilities: impl Iterator<Item = &'a str>,
    tools: &[ToolView],
    (name, host): (&str, Option<&str>),
) -> Vec<ReviewAsk> {
    capabilities
        .map(|capability| ReviewAsk {
            label: label(capability, tools),
            sentence: permission_sentence(capability, name, host),
        })
        .collect()
}

fn label(
    capability: &str,
    tools: &[ToolView],
) -> String {
    let label = permission_label(capability);
    if capability != MCP || tools.is_empty() {
        return label;
    }
    let names: Vec<&str> = tools.iter().map(|tool| tool.name.as_str()).collect();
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
    const WAITING: &str = r#"[{"id":"dw","desired":"enabled","state":"running","version":"1.2.0","author":"Ada","adds":[{"kind":"ide-tab","title":"Workflows"}],"tools":[{"name":"run"},{"name":"stop"}],"stagedVersion":"1.3.0","staged":{"version":"1.3.0","adds":[{"kind":"command","title":"Prune"}],"tools":[{"name":"prune","description":"Prune all"}],"grants":["mcp","process:rm"],"templates":["rm -rf build"]}}]"#;
    const RUNNING: &str =
        r#"[{"id":"dw","desired":"enabled","state":"running","version":"1.2.0"}]"#;
    const ANNOUNCED: &str = r#"[{"id":"dw","desired":"enabled","state":"running","version":"1.2.0","stagedVersion":"1.3.0"}]"#;
    const GRANTS: &str = r#"[
        {"extension":"dw","capability":"process:git","state":"needs-approval"},
        {"extension":"dw","capability":"mcp","state":"needs-approval"},
        {"extension":"dw","capability":"net:github.com","state":"approved"}
    ]"#;

    fn asked(review: &Review) -> Vec<&str> {
        review.asks.iter().map(|ask| ask.label.as_str()).collect()
    }

    fn added(review: &Review) -> Vec<(&'static str, String)> {
        let adds = review.adds.iter();
        adds.map(|add| (add.kind, add.names.join(", "))).collect()
    }

    type Listed = (ReviewPurpose, &'static str, &'static [&'static str]);
    type Case = (
        &'static str,
        &'static str,
        &'static str,
        ReviewPurpose,
        Option<Listed>,
    );

    const FRESH: Listed = (
        ReviewPurpose::TurnOn,
        "1.2.0",
        &[
            "Run git",
            "Give agents its tools: run, stop",
            "Connect to github.com",
        ],
    );
    const UPDATE: Listed = (
        ReviewPurpose::Update,
        "1.3.0",
        &["Give agents its tools: prune", "Run rm"],
    );
    const ASKED: [Case; 6] = [
        (
            "a new extension",
            OFF,
            "dw",
            ReviewPurpose::TurnOn,
            Some(FRESH),
        ),
        (
            "an update",
            WAITING,
            "dw",
            ReviewPurpose::Update,
            Some(UPDATE),
        ),
        (
            "an unknown extension",
            OFF,
            "gone",
            ReviewPurpose::TurnOn,
            None,
        ),
        ("one already on", RUNNING, "dw", ReviewPurpose::TurnOn, None),
        (
            "nothing waiting",
            RUNNING,
            "dw",
            ReviewPurpose::Update,
            None,
        ),
        ("not here yet", ANNOUNCED, "dw", ReviewPurpose::Update, None),
    ];

    fn waiting_while_off() -> String {
        WAITING
            .replace(r#""desired":"enabled""#, r#""desired":"disabled""#)
            .replace(r#""state":"running""#, r#""state":"off""#)
    }

    fn each_review_lists_the_permissions_of_the_version_it_is_about() {
        for (what, records, id, purpose, expected) in ASKED {
            let review = registry(records, GRANTS).review(id, purpose, None);
            let listed = review
                .as_ref()
                .map(|review| (review.purpose, review.version.as_str(), asked(review)));
            let expected =
                expected.map(|(purpose, version, asks)| (purpose, version, asks.to_vec()));
            assert_eq!(listed, expected, "{what}");
        }
    }

    fn switching_on_asks_about_the_installed_version_and_leaves_its_update_waiting() {
        const APPROVED: &str = r#"[{"extension":"dw","capability":"mcp","state":"approved"}]"#;
        let registry = registry(&waiting_while_off(), APPROVED);
        let review = |purpose| registry.review("dw", purpose, None).unwrap();
        let turn_on = review(ReviewPurpose::TurnOn);
        assert_eq!(
            (turn_on.version.as_str(), asked(&turn_on)),
            ("1.2.0", vec!["Give agents its tools: run, stop"])
        );
        assert_eq!(review(ReviewPurpose::Update).version, "1.3.0");
    }

    fn a_never_reviewed_extension_has_no_update_to_accept_yet() {
        let registry = registry(&waiting_while_off(), GRANTS);
        assert_eq!(registry.review("dw", ReviewPurpose::Update, None), None);
    }

    fn a_review_carries_the_digest_of_the_version_it_is_about() {
        const DIGESTS: &str = r#"[{"id":"dw","desired":"disabled","state":"off","review":"d1","staged":{"version":"2","review":"d2"}}]"#;
        let registry = registry(DIGESTS, "[]");
        let cases = [(ReviewPurpose::TurnOn, "d1"), (ReviewPurpose::Update, "d2")];
        for (purpose, digest) in cases {
            let review = registry.review("dw", purpose, None).unwrap();
            assert_eq!(review.reviewed, digest, "{purpose:?}");
        }
    }

    fn a_review_says_what_the_extension_is_in_its_own_words() {
        const DESCRIBED: &str = r#"[{"id":"dw","desired":"disabled","state":"off","version":"1.2.0","description":"Runs checklists."}]"#;
        let review = registry(DESCRIBED, "[]")
            .review("dw", ReviewPurpose::TurnOn, None)
            .unwrap();
        assert_eq!(
            review.identity(),
            ["Runs checklists.", "1.2.0 · unknown author"]
        );
    }

    fn an_update_lists_only_what_the_waiting_version_adds() {
        let review = registry(WAITING, GRANTS)
            .review("dw", ReviewPurpose::Update, None)
            .unwrap();
        let tools: Vec<&str> = review.tools.iter().map(|tool| tool.name.as_str()).collect();
        assert_eq!(added(&review), [("Command palette", "Prune".to_owned())]);
        assert_eq!(tools, ["prune"]);
        assert_eq!(review.commands, ["rm -rf build"]);
    }

    fn review_carries_the_declared_identity_additions_tools_and_the_remote_host() {
        let review = registry(OFF, GRANTS)
            .review("dw", ReviewPurpose::TurnOn, Some("build-box"))
            .unwrap();
        let identity = (&review.name, &review.version, &review.author, &review.host);
        let named = (
            &"Workflows".to_owned(),
            &"1.2.0".to_owned(),
            &"Ada".to_owned(),
            &Some("build-box".to_owned()),
        );
        assert_eq!(identity, named);
        assert_eq!(added(&review), [("Tabs", "Workflows".to_owned())]);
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

    const CASES: [fn(); 7] = [
        a_review_carries_the_digest_of_the_version_it_is_about,
        a_review_says_what_the_extension_is_in_its_own_words,
        each_review_lists_the_permissions_of_the_version_it_is_about,
        switching_on_asks_about_the_installed_version_and_leaves_its_update_waiting,
        a_never_reviewed_extension_has_no_update_to_accept_yet,
        an_update_lists_only_what_the_waiting_version_adds,
        review_carries_the_declared_identity_additions_tools_and_the_remote_host,
    ];

    #[test]
    fn a_review_asks_about_the_version_it_is_for() {
        for case in CASES {
            case();
        }
    }
}
