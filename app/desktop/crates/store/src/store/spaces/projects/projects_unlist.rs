use daemonapi::Frame;

use crate::model::live::SPACES_SCOPE;
use crate::model::live::State;
use crate::store::Store;

impl Store {
    pub fn unlist_chat(
        &self,
        (project, chat): (&str, &str),
    ) {
        let scope = format!("space:{project}");
        self.hub
            .edit(|state| unlist(state, (&scope, "thread"), chat));
    }

    pub fn unlist_project(
        &self,
        project: &str,
    ) {
        self.hub
            .edit(|state| unlist(state, (SPACES_SCOPE, "space"), project));
    }
}

fn unlist(
    state: &mut State,
    (scope, kind): (&str, &str),
    id: &str,
) {
    let Some(host) = state.hosts.first_mut() else {
        return;
    };
    host.store.apply(Frame::Entity {
        scope: scope.to_owned(),
        kind: kind.to_owned(),
        id: id.to_owned(),
        v: u64::MAX,
        data: None,
        gone: true,
    });
}

#[cfg(test)]
mod tests {
    use crate::test_support::local_store;

    #[tokio::test]
    async fn an_unlisted_chat_is_listed_no_more() {
        let data = local_store(1);
        data.list_chat(("p", "c"), "one");
        data.unlist_chat(("p", "c"));
        assert_eq!(data.listed_space("c"), None);
    }
}
