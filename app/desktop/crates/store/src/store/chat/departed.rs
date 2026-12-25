use crate::Store;
use crate::model::sidebar::reads::sync_on;
use sidebar::ScopeSync;

impl Store {
    pub fn take_departed_chats(&self) -> Vec<String> {
        self.hub.quietly(|state| {
            let mut departed = std::mem::take(&mut state.left.threads);
            departed.extend(
                state
                    .hosts
                    .iter_mut()
                    .flat_map(|slot| slot.store.take_departed()),
            );
            departed
        })
    }

    pub fn missing_chats(
        &self,
        named: &[String],
    ) -> Option<Vec<String>> {
        self.hub.read(|state| {
            let mut hosts = state.hosts.iter();
            let heard = hosts.all(|slot| matches!(sync_on(state, &slot.spec.id), ScopeSync::Ready));
            let missing = named
                .iter()
                .filter(|chat| state.client_of_chat(chat).is_none());
            heard.then(|| missing.cloned().collect())
        })
    }

    pub fn take_departed_projects(&self) -> Vec<String> {
        self.hub.quietly(|state| {
            let mut departed = std::mem::take(&mut state.left.spaces);
            departed.extend(
                state
                    .hosts
                    .iter_mut()
                    .flat_map(|slot| slot.store.take_departed_spaces()),
            );
            departed
        })
    }
}

#[cfg(test)]
mod tests {
    use daemonapi::Frame;

    const SPACE: &str = r#"{"t":"entity","scope":"spaces","kind":"space","id":"p","v":1,"data":{"id":"p","name":"Remote"}}"#;
    const THREAD: &str = r#"{"t":"entity","scope":"space:p","kind":"thread","id":"c","v":1,"data":{"thread":"c","spaceId":"p"}}"#;

    #[tokio::test]
    async fn a_removed_host_takes_its_chats_and_projects_with_it() {
        let data = crate::test_support::paired_store("h1");
        let [space, thread] = [SPACE, THREAD].map(|text| Frame::decode(text).unwrap());
        data.hub.apply("h1", space);
        data.hub.apply("h1", thread);
        data.fleet.forget("h1");
        assert_eq!(data.take_departed_chats(), ["c"], "its chats' views close");
        assert_eq!(
            data.take_departed_projects(),
            ["p"],
            "its spaces' views close"
        );
        assert!(data.take_departed_chats().is_empty(), "named once");
    }

    #[tokio::test]
    async fn no_chat_is_missing_until_every_host_was_heard_in_full() {
        let data = crate::test_support::paired_store("h1");
        let named = ["gone".to_owned()];
        assert_eq!(data.missing_chats(&named), None);
    }
}
