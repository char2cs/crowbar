use crate::Store;

impl Store {
    #[must_use]
    pub fn lists_workspace(
        &self,
        workspace: &str,
    ) -> bool {
        self.hub.read(|state| {
            let mut hosts = state.hosts.iter();
            hosts.any(|slot| slot.store.workspaces.get(workspace).is_some())
        })
    }
}

#[cfg(test)]
mod tests {
    use daemonapi::Frame;

    use crate::test_support::local_store;

    const WORKSPACE: &str = r#"{"t":"entity","scope":"projects","kind":"workspace","id":"w","v":1,"data":{"id":"w","projectId":"p"}}"#;
    const WORKSPACE_GONE: &str =
        r#"{"t":"entity","scope":"projects","kind":"workspace","id":"w","v":2,"gone":true}"#;

    fn listed_after(
        data: &crate::Store,
        text: &str,
    ) -> bool {
        let frame = Frame::decode(text).unwrap();
        data.hub.edit(|state| state.apply("local", frame));
        data.lists_workspace("w")
    }

    #[tokio::test]
    async fn a_workspace_is_listed_until_the_daemon_removes_it() {
        let data = local_store(1);
        let seen = [WORKSPACE, WORKSPACE_GONE].map(|text| listed_after(&data, text));
        assert_eq!(seen, [true, false]);
    }
}
