use sidebar::ProjectId;

use crate::Store;
use crate::live::DraftThread;
use crate::plan::create::{draft, landing};

impl Store {
    /// A new, unsent thread for the project's home workspace, once that is loaded.
    #[must_use]
    pub fn home_draft(
        &self,
        project: &ProjectId,
    ) -> Option<DraftThread> {
        let id = daemonapi::Uuid::random().to_string();
        self.hub.read(|state| {
            let drafted = draft::home_draft(state, project, &id);
            drafted.ok().map(|(_, thread)| thread)
        })
    }

    /// Whether a new thread starts as a draft in the chat, not on the terminal.
    #[must_use]
    pub fn drafts_new_threads(&self) -> bool {
        self.hub.read(landing::drafts_new_threads)
    }
}

#[cfg(test)]
mod tests {
    use daemonapi::Frame;
    use settings::Value;
    use sidebar::ProjectId;

    use crate::Store;
    use crate::test_support::local_store;

    const PROJECT: &str = r#"{"t":"entity","scope":"projects","kind":"project","id":"p","v":1,"data":{"id":"p","name":"P"}}"#;
    const HOME: &str = r#"{"t":"entity","scope":"projects","kind":"workspace","id":"hw","v":1,"data":{"id":"hw","projectId":"p"}}"#;

    fn hear(
        data: &Store,
        text: &str,
    ) {
        let frame = Frame::decode(text).unwrap();
        data.hub.edit(|state| state.apply("local", frame));
    }

    fn prefers(stored: Option<Value>) -> Store {
        let data = local_store(1);
        let reader = move |_: &settings::Key| stored.clone();
        data.hub.read(|state| state.settings.install(reader));
        data
    }

    #[tokio::test]
    async fn a_space_s_home_draft_exists_once_its_home_workspace_is_loaded() {
        let data = local_store(1);
        let project = ProjectId::from("p");
        assert_eq!(data.home_draft(&project), None, "not loaded");
        hear(&data, PROJECT);
        hear(&data, HOME);
        let draft = data.home_draft(&project).unwrap();
        assert!(crate::DraftThread::is_draft(&draft.id), "{}", draft.id);
        assert_eq!(
            (draft.project, draft.repo, draft.workspace, draft.parent),
            ("p".into(), String::new(), "hw".into(), String::new())
        );
    }

    const CASES: &[(Option<Value>, bool)] = &[
        (None, true),
        (Some(Value::Bool(true)), true),
        (Some(Value::Bool(false)), false),
    ];

    #[tokio::test]
    async fn new_threads_are_drafted_unless_the_terminal_is_the_default() {
        let wrong: Vec<_> = CASES
            .iter()
            .filter(|(stored, drafts)| prefers(stored.clone()).drafts_new_threads() != *drafts)
            .collect();
        assert!(wrong.is_empty(), "failed cases: {wrong:?}");
    }
}
