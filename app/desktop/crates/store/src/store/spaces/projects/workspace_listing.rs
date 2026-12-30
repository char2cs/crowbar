use crate::Store;
use crate::model::live::HostSlot;

impl Store {
    #[must_use]
    pub fn lists_workspace(
        &self,
        workspace: &str,
    ) -> bool {
        self.hub.read(|state| {
            let mut hosts = state.hosts.iter();
            hosts.any(|slot| lists(slot, workspace))
        })
    }
}

fn lists(
    slot: &HostSlot,
    workspace: &str,
) -> bool {
    let thread = slot.store.threads.get(workspace).is_some();
    thread || slot.store.folders.get(workspace).is_some()
}

#[cfg(test)]
mod tests {
    use daemonapi::Frame;

    use crate::test_support::local_store;

    const THREAD: &str = r#"{"t":"entity","scope":"space:p","kind":"thread","id":"w","v":1,"data":{"thread":"w","spaceId":"p"}}"#;
    const THREAD_GONE: &str =
        r#"{"t":"entity","scope":"space:p","kind":"thread","id":"w","v":2,"gone":true}"#;

    fn listed_after(
        data: &crate::Store,
        text: &str,
    ) -> bool {
        let frame = Frame::decode(text).unwrap();
        data.hub.edit(|state| state.apply("local", frame));
        data.lists_workspace("w")
    }

    #[tokio::test]
    async fn a_thread_is_listed_until_the_daemon_removes_it() {
        let data = local_store(1);
        let seen = [THREAD, THREAD_GONE].map(|text| listed_after(&data, text));
        assert_eq!(seen, [true, false]);
    }
}
