use crate::model::live::panel_loader::load_directory;
use crate::model::live::state::Hub;

pub(crate) struct ReloadTarget {
    pub(crate) client: Option<daemonapi::Client>,
    pub(crate) chat: String,
    pub(crate) directory: String,
}

impl ReloadTarget {
    pub(crate) async fn load(
        self,
        hub: &Hub,
    ) {
        if let Some(client) = self.client {
            load_directory(hub, &client, (&self.chat, &self.directory)).await;
        }
    }
}

pub(crate) async fn load_all(
    hub: &Hub,
    targets: Vec<ReloadTarget>,
) {
    for target in targets {
        target.load(hub).await;
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use super::*;
    use crate::test_support::state;

    #[tokio::test]
    async fn without_a_client_nothing_is_loaded() {
        let (state, _) = state();
        let hub = Hub::new(state, Arc::new(|| ()));
        let target = ReloadTarget {
            client: None,
            chat: "hc".into(),
            directory: "src".into(),
        };
        load_all(&hub, vec![target]).await;
        assert!(hub.read(|state| crate::test_support::main_panel(state).listings.is_empty()));
    }
}
