use slotview::Action;

use crate::model::live::FolderRecord;
use crate::model::live::FolderStateKind;
use crate::model::sidebar::rows::appearance::decor::Decor;
use crate::slots::Target;

impl Decor<'_> {
    pub(crate) fn offer_retry(
        &self,
        actions: &mut Vec<Action>,
        (folder, targets): (&FolderRecord, &[Target]),
    ) {
        let failed = folder.state.kind == FolderStateKind::Failed;
        let daemon_failed = failed && !folder.state.operation.is_empty();
        let owner_speaks = self.is_off(&folder.owner) || self.has_pushed(targets, &folder.owner);
        if !daemon_failed || owner_speaks {
            return;
        }
        let missing = |retry: &&Action| {
            let same =
                |action: &Action| action.extension == retry.extension && action.id == retry.id;
            retry.extension == folder.owner && !actions.iter().any(same)
        };
        let offered: Vec<Action> = self.retries.iter().filter(missing).cloned().collect();
        actions.extend(offered);
    }

    pub(crate) fn withhold_retry(
        &self,
        actions: &mut Vec<Action>,
    ) {
        actions.retain(|action| {
            let retries =
                |retry: &Action| retry.extension == action.extension && retry.id == action.id;
            !self.retries.iter().any(retries)
        });
    }
}

#[cfg(test)]
mod tests {
    use crate::slots::SlotStore;

    type Offered = (
        &'static str,
        &'static str,
        Option<&'static str>,
        &'static [&'static str],
    );

    const DAEMON_FAILED: &str = r#"{"kind":"failed","operation":"op"}"#;

    const RETRIES: [Offered; 5] = [
        ("enabled:running", DAEMON_FAILED, None, &["git.retry"]),
        ("enabled:running", r#"{"kind":"failed"}"#, None, &[]),
        (
            "enabled:running",
            r#"{"kind":"busy","operation":"op"}"#,
            None,
            &[],
        ),
        ("enabled:running", DAEMON_FAILED, Some("git.plain"), &[]),
        ("disabled:off", DAEMON_FAILED, None, &[]),
    ];

    async fn offered(
        status: &str,
        state_of_folder: &str,
        pushed: Option<&str>,
    ) -> Vec<String> {
        let (mut state, _) = crate::test_support::rigs::modal_rig::rig(status, None)
            .await
            .unwrap();
        let store = &mut state.hosts[0].store;
        let mut folder = store.folders.get("r").unwrap().clone();
        folder.state = serde_json::from_str(state_of_folder).unwrap();
        store.folders.put("r", 2, folder);
        if let Some(action) = pushed {
            push(&state.hosts[0].slots, action);
        }
        let rows = crate::model::sidebar::reads::tree(&state, &"p".into()).rows;
        let row = rows.iter().find(|row| row.id.as_str() == "rdo").unwrap();
        let actions = row.actions.iter().map(|action| action.id.clone());
        actions.filter(|id| id == "git.retry").collect()
    }

    fn push(
        slots: &SlotStore,
        action: &str,
    ) {
        let snapshot = format!(
            r#"{{"revision":1,"entries":[{{"owner":"git","targetKind":"folder","targetId":"r","surface":"row.actions","items":[{{"kind":"actions","data":[{{"id":"{action}"}}]}}]}}]}}"#
        );
        slots.open_space("p");
        slots.load("p", serde_json::from_str(&snapshot).unwrap());
    }

    async fn assert_offered(cases: &[Offered]) {
        for &(status, folder, pushed, wanted) in cases {
            let shown = offered(status, folder, pushed).await;
            assert_eq!(shown, wanted, "{status} {folder} {pushed:?}");
        }
    }

    #[tokio::test]
    async fn a_folder_the_daemon_failed_offers_the_owners_retry() {
        assert_offered(&RETRIES).await;
    }

    #[tokio::test]
    async fn a_failed_folder_whose_thread_is_gone_offers_no_retry() {
        let (mut state, _) = crate::test_support::rigs::modal_rig::rig("enabled:running", None)
            .await
            .unwrap();
        let store = &mut state.hosts[0].store;
        let mut folder = store.folders.get("r").unwrap().clone();
        folder.state = serde_json::from_str(DAEMON_FAILED).unwrap();
        folder.for_thread = "gone".into();
        store.folders.put("r", 2, folder);
        let left_behind = serde_json::json!({"id": "op", "kind": "thread.create",
            "state": "failed", "spaceId": "p", "folderId": "r", "threadId": "gone"});
        store
            .operations
            .put("op", 1, serde_json::from_value(left_behind).unwrap());
        push(&state.hosts[0].slots, "git.retry");
        let rows = crate::model::sidebar::reads::tree(&state, &"p".into()).rows;
        assert!(
            rows.iter().all(|row| row.id.as_str() != "gone"),
            "no thread row"
        );
        let row = rows.iter().find(|row| row.id.as_str() == "r").unwrap();
        let shown: Vec<&str> = row
            .actions
            .iter()
            .map(|action| action.id.as_str())
            .collect();
        assert!(!shown.contains(&"git.retry"), "{shown:?}");
    }
}
