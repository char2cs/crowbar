use serde_json::Value;

use super::param::Param;
use super::then::Then;
use crate::footer::Mode;
use crate::model::live::{DraftThread, Origin, Outcome, State, chat_project};

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct Followed {
    extension: String,
    space: Option<String>,
    pane: Option<String>,
    origin: Option<Origin>,
}

impl Followed {
    pub(crate) fn new(
        extension: &str,
        space: Option<&str>,
    ) -> Self {
        Self {
            extension: extension.to_owned(),
            space: space.map(str::to_owned),
            pane: None,
            origin: None,
        }
    }

    pub(crate) fn asked_from(
        self,
        origin: Origin,
    ) -> Self {
        Self {
            origin: Some(origin),
            ..self
        }
    }

    pub(crate) fn started_by(
        self,
        pane: &str,
    ) -> Self {
        Self {
            pane: Some(pane.to_owned()),
            ..self
        }
    }

    pub(crate) fn outcome(
        &self,
        state: &State,
        answer: &Value,
    ) -> Option<Outcome> {
        let then = serde_json::from_value(answer.get("then")?.clone()).ok()?;
        self.followed_by(state, then)
            .map(|outcome| self.addressed(outcome))
    }

    fn followed_by(
        &self,
        state: &State,
        then: Then,
    ) -> Option<Outcome> {
        match then {
            Then::OpenIdeTab { tab, params } => Some(self.tab(tab, params)),
            Then::OpenThread { thread } => self.thread(state, thread),
            Then::EnterFolder { folder } => Some(Outcome::EnterFolder(folder)),
            Then::RevealFolder { folder } => Some(Outcome::RevealFolder(folder)),
            Then::ShowPanel { panel } => Some(self.panel(panel)),
            Then::OpenNewThread { parent, mode } => self.draft(parent, &mode),
            Then::Attach { type_id, blob_key } => Some(Outcome::Attach {
                pane: self.pane.clone()?,
                type_id,
                blob_key,
            }),
            Then::Ignored => None,
        }
    }

    pub(crate) fn opening(
        &self,
        opens: keymap::Opens,
    ) -> Outcome {
        let opened = match opens {
            keymap::Opens::IdeTab(tab) => self.tab(tab, Vec::new()),
            keymap::Opens::Sidebar(panel) => self.panel(panel),
        };
        self.addressed(opened)
    }

    fn addressed(
        &self,
        outcome: Outcome,
    ) -> Outcome {
        match self.origin.clone() {
            Some(origin) => Outcome::AskedFrom {
                origin,
                then: Box::new(outcome),
            },
            None => outcome,
        }
    }

    fn tab(
        &self,
        tab: String,
        params: Vec<Param>,
    ) -> Outcome {
        Outcome::OpenIdeTab {
            extension: self.extension.clone(),
            tab,
            params: params.into_iter().map(Param::pair).collect(),
        }
    }

    fn thread(
        &self,
        state: &State,
        thread: String,
    ) -> Option<Outcome> {
        let project = chat_project::of(state, &thread).or_else(|| self.space.clone())?;
        Some(Outcome::OpenChat {
            chat: thread,
            project,
        })
    }

    fn panel(
        &self,
        panel: String,
    ) -> Outcome {
        Outcome::ShowPanel(sidebar::ExtensionPanel::new(self.extension.clone(), panel))
    }

    fn draft(
        &self,
        parent: String,
        mode: &str,
    ) -> Option<Outcome> {
        Some(Outcome::OpenDraft(
            DraftThread {
                id: String::new(),
                space: self.space.clone()?,
                folder: parent,
                parent: String::new(),
                mode: Mode::of(mode)?,
            }
            .placed(),
        ))
    }
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;
    use crate::test_support::state;

    fn outcome_of(then: &Value) -> Option<Outcome> {
        let (state, _) = state();
        Followed::new("git", Some("p"))
            .started_by("pane-1")
            .outcome(&state, &json!({"value": "{}", "then": then}))
    }

    fn check(cases: &[(Value, Outcome)]) {
        for (then, wanted) in cases {
            assert_eq!(outcome_of(then), Some(wanted.clone()), "{then}");
        }
    }

    #[test]
    fn an_ide_tab_follow_up_becomes_the_outcome_that_opens_it_with_its_params() {
        let cases = [
            (
                json!({"kind": "open-ide-tab", "tab": "review", "params": [{"id": "file", "value": "a.rs"}]}),
                Outcome::OpenIdeTab {
                    extension: "git".into(),
                    tab: "review".into(),
                    params: vec![("file".into(), "a.rs".into())],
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
        ];
        check(&cases);
    }

    #[test]
    fn each_follow_up_naming_a_thread_folder_or_panel_becomes_the_outcome_that_opens_it() {
        let cases = [
            (
                json!({"kind": "open-thread", "thread": "t9"}),
                Outcome::OpenChat {
                    chat: "t9".into(),
                    project: "p".into(),
                },
            ),
            (
                json!({"kind": "enter-folder", "folder": "f"}),
                Outcome::EnterFolder("f".into()),
            ),
            (
                json!({"kind": "reveal-folder", "folder": "f"}),
                Outcome::RevealFolder("f".into()),
            ),
            (
                json!({"kind": "show-panel", "panel": "changes"}),
                Outcome::ShowPanel(sidebar::ExtensionPanel::new("git", "changes")),
            ),
            (
                json!({"kind": "attach", "attachmentType": "drawing", "blob": "blob-1"}),
                Outcome::Attach {
                    pane: "pane-1".into(),
                    type_id: "drawing".into(),
                    blob_key: "blob-1".into(),
                },
            ),
        ];
        check(&cases);
    }

    #[test]
    fn an_attach_follow_up_of_a_run_no_pane_started_is_not_honoured() {
        let (state, _) = state();
        let answer = json!({"then": {"kind": "attach", "attachmentType": "drawing", "blob": "b"}});
        assert_eq!(
            Followed::new("git", Some("p")).outcome(&state, &answer),
            None
        );
    }

    #[test]
    fn a_new_thread_follow_up_drafts_a_thread_in_the_named_folder_with_its_mode() {
        let then = json!({"kind": "open-new-thread", "parent": "f", "mode": "import"});
        let Some(Outcome::OpenDraft(draft)) = outcome_of(&then) else {
            panic!("no draft");
        };
        let shape = (draft.space.as_str(), draft.folder.as_str(), draft.mode);
        assert_eq!(shape, ("p", "f", Mode::Import));
        assert!(DraftThread::is_draft(&draft.id));
    }

    #[test]
    fn an_answer_with_no_usable_follow_up_opens_nothing() {
        let cases = [
            json!({"kind": "enter-folder"}),
            json!({"kind": "attach", "type_id": "text", "blob_key": "b"}),
            json!({"kind": "open-new-thread", "parent": "f", "mode": "clone"}),
            json!({"kind": "open-thread"}),
            json!({"kind": "unheard-of"}),
            json!({"kind": "open-file", "path": "a/b.rs"}),
            json!("open-thread"),
        ];
        for then in cases {
            assert_eq!(outcome_of(&then), None, "{then}");
        }
        let (state, _) = state();
        let bare = json!({"value": "{}"});
        assert_eq!(Followed::new("git", Some("p")).outcome(&state, &bare), None);
    }

    #[test]
    fn a_follow_up_of_a_run_a_window_asked_for_is_addressed_to_that_window() {
        let (state, _) = state();
        let origin = Origin::of(&state, crate::model::live::Follower::MAIN);
        let asked = Followed::new("git", Some("p")).asked_from(origin.clone());
        let answer = json!({"then": {"kind": "enter-folder", "folder": "f"}});
        let wanted = Outcome::AskedFrom {
            origin,
            then: Box::new(Outcome::EnterFolder("f".into())),
        };
        assert_eq!(asked.outcome(&state, &answer), Some(wanted));
    }

    #[test]
    fn a_thread_follow_up_names_the_project_the_thread_belongs_to_else_the_actions_space() {
        let (state, _) = state();
        let answer = json!({"then": {"kind": "open-thread", "thread": "t"}});
        let asked = Followed::new("git", Some("other")).outcome(&state, &answer);
        let wanted = Outcome::OpenChat {
            chat: "t".into(),
            project: "p".into(),
        };
        assert_eq!(asked, Some(wanted));
        let spaceless = Followed::new("git", None).outcome(
            &state,
            &json!({"then": {"kind": "open-thread", "thread": "ghost"}}),
        );
        assert_eq!(spaceless, None);
    }
}
