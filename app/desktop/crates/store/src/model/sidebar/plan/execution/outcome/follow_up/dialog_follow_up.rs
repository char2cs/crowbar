use serde_json::{Value, json};

use crate::model::live::{Outcome, State};
use crate::model::sidebar::plan::execution::outcome::follow_up::followed::Followed;
use crate::store::Store;

impl Store {
    pub fn follow_dialog(
        &self,
        (extension, space): (&str, Option<&str>),
        pane: Option<&str>,
        then: &Value,
    ) -> Option<Outcome> {
        let followed = Followed::new(extension, space);
        let started = match pane {
            Some(pane) => followed.started_by(pane),
            None => followed,
        };
        self.hub.read(|state| outcome_of(state, &started, then))
    }
}

fn outcome_of(
    state: &State,
    followed: &Followed,
    then: &Value,
) -> Option<Outcome> {
    let outcome = followed.outcome(state, &json!({ "then": then }));
    if outcome.is_none() {
        tracing::warn!(%then, "a dialog's follow-up is not one the shell runs");
    }
    outcome
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::footer::Mode;
    use crate::model::live::DraftThread;
    use crate::test_support::state;

    fn followed(
        pane: Option<&str>,
        then: &Value,
    ) -> Option<Outcome> {
        let (state, _) = state();
        let started = Followed::new("git", Some("p"));
        let started = match pane {
            Some(pane) => started.started_by(pane),
            None => started,
        };
        outcome_of(&state, &started, then)
    }

    fn table() -> [(Value, Outcome); 6] {
        [
            (
                json!({"kind": "reveal-folder", "folder": "f"}),
                Outcome::RevealFolder("f".into()),
            ),
            (
                json!({"kind": "show-panel", "panel": "changes"}),
                Outcome::ShowPanel(sidebar::ExtensionPanel::new("git", "changes")),
            ),
            (
                json!({"kind": "open-thread", "thread": "t"}),
                Outcome::OpenChat {
                    chat: "t".into(),
                    project: "p".into(),
                },
            ),
            (
                json!({"kind": "enter-folder", "folder": "f"}),
                Outcome::EnterFolder("f".into()),
            ),
            (
                json!({"kind": "attach", "attachmentType": "drawing", "blob": "b"}),
                Outcome::Attach {
                    pane: "pane-1".into(),
                    type_id: "drawing".into(),
                    blob_key: "b".into(),
                },
            ),
            (
                json!({"kind": "open-ide-tab", "tab": "review"}),
                Outcome::OpenIdeTab {
                    extension: "git".into(),
                    tab: "review".into(),
                    params: Vec::new(),
                },
            ),
        ]
    }

    #[test]
    fn every_follow_up_of_a_dialog_becomes_the_outcome_the_shell_runs() {
        for (then, wanted) in table() {
            assert_eq!(followed(Some("pane-1"), &then), Some(wanted), "{then}");
        }
        let thread = json!({"kind": "open-new-thread", "parent": "f", "mode": "import"});
        let Some(Outcome::OpenDraft(draft)) = followed(None, &thread) else {
            panic!("no draft");
        };
        let shape = (draft.space.as_str(), draft.folder.as_str(), draft.mode);
        assert_eq!(shape, ("p", "f", Mode::Import));
        assert!(DraftThread::is_draft(&draft.id));
    }

    #[test]
    fn an_unknown_follow_up_and_an_attach_without_a_pane_give_nothing() {
        let attach = json!({"kind": "attach", "attachmentType": "drawing", "blob": "b"});
        assert_eq!(followed(None, &attach), None);
        assert_eq!(followed(None, &json!({"kind": "unheard-of"})), None);
    }
}
