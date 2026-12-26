use crate::Store;
use crate::model::live::DraftThread;
use crate::model::live::State;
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

    #[must_use]
    pub fn listed_space(
        &self,
        chat: &str,
    ) -> Option<String> {
        self.hub.read(|state| {
            let mut hosts = state.hosts.iter();
            hosts.find_map(|slot| Some(slot.store.threads.get(chat)?.space_id.clone()))
        })
    }

    #[must_use]
    pub fn is_gone_chat(
        &self,
        chat: &str,
        space: Option<&str>,
    ) -> bool {
        if chat.is_empty() || DraftThread::is_draft(chat) {
            return false;
        }
        self.hub.read(|state| left(state, (chat, space)))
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

fn left(
    state: &State,
    (chat, space): (&str, Option<&str>),
) -> bool {
    if state.client_of_chat(chat).is_some() {
        return false;
    }
    let mut hosts = state.hosts.iter();
    let heard = hosts.all(|slot| matches!(sync_on(state, &slot.spec.id), ScopeSync::Ready));
    heard && space.is_none_or(|space| lists_space(state, space))
}

fn lists_space(
    state: &State,
    space: &str,
) -> bool {
    let mut hosts = state.hosts.iter();
    hosts.any(|slot| slot.store.spaces.get(space).is_some())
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
}
