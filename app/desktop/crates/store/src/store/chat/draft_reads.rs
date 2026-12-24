use sidebar::ProjectId;

use crate::Store;
use crate::model::live::DraftThread;
use crate::model::sidebar::plan::mutation::create::{draft, landing};

impl Store {
    #[must_use]
    pub fn home_draft(
        &self,
        project: &ProjectId,
    ) -> Option<DraftThread> {
        self.draft_in(project, "")
    }

    #[must_use]
    pub fn draft_in(
        &self,
        project: &ProjectId,
        folder: &str,
    ) -> Option<DraftThread> {
        self.hub.read(|state| {
            let drafted = draft::draft_in(state, project, folder);
            drafted.ok().map(|(_, thread)| thread)
        })
    }

    #[must_use]
    pub fn settled_draft(
        &self,
        draft: DraftThread,
    ) -> DraftThread {
        self.hub
            .read(|state| crate::model::sidebar::reads::owner_of::settled(state, draft))
    }

    #[must_use]
    pub fn draft_outside_gone_folder(
        &self,
        draft: &DraftThread,
    ) -> Option<DraftThread> {
        self.hub
            .read(|state| crate::model::sidebar::reads::owner_of::outside_gone_folder(state, draft))
    }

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

    const PROJECT: &str = r#"{"t":"entity","scope":"spaces","kind":"space","id":"p","v":1,"data":{"id":"p","name":"P"}}"#;

    fn hear(
        data: &Store,
        text: &str,
    ) {
        let frame = Frame::decode(text).unwrap();
        data.hub.edit(|state| state.apply("local", frame));
    }

    fn prefers(stored: Option<Value>) -> Store {
        let data = local_store(1);
        let reader = move |_: &settings::Key, _: &crate::model::live::SettingScope| stored.clone();
        data.hub.read(|state| state.settings.install(reader));
        data
    }

    #[tokio::test]
    async fn a_space_s_home_draft_exists_once_the_space_is_loaded() {
        let data = local_store(1);
        let project = ProjectId::from("p");
        assert_eq!(data.home_draft(&project), None, "not loaded");
        hear(&data, PROJECT);
        let draft = data.home_draft(&project).unwrap();
        let inside = data.draft_in(&project, "w").unwrap();
        assert_eq!(inside.folder, "w");
        assert_ne!(inside.id, draft.id, "each folder's box keeps its own text");
        assert_eq!(data.draft_in(&project, ""), Some(draft.clone()));
        let restarted = local_store(2);
        hear(&restarted, PROJECT);
        let again = restarted.home_draft(&project).unwrap();
        assert_eq!(again.id, draft.id, "the text typed there is found again");
        assert!(crate::DraftThread::is_draft(&draft.id), "{}", draft.id);
        assert_eq!(
            (draft.space, draft.folder, draft.parent),
            ("p".into(), String::new(), String::new())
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
