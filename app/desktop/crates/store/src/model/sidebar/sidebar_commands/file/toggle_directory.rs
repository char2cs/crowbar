use std::sync::Arc;

use super::super::SidebarCommands;
use crate::model::live::panel_loader;

impl SidebarCommands {
    pub(in super::super) fn toggle(
        &self,
        path: &str,
    ) {
        let (open, listed, chat, client) = self.hub.edit_view(|state| {
            let workspace =
                crate::model::sidebar::reads::file::files::followed_workspace_id(state).to_owned();
            let open = state.panels.expansions.toggle(&workspace, path);
            let chat = state.panels.chat.clone();
            let client = chat.as_deref().and_then(|chat| state.client_of_chat(chat));
            (open, state.panels.listings.contains_key(path), chat, client)
        });
        let (Some(chat), Some(client)) = (chat, client) else {
            return;
        };
        if !open || listed {
            return;
        }
        let (hub, path) = (Arc::clone(&self.hub), path.to_owned());
        let outcome = Arc::clone(&self.outcome);
        self.handle.spawn(async move {
            panel_loader::load_reported(&hub, (&client, &outcome), (&chat, &path)).await;
        });
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use sidebar::{Command, Sink};

    use super::*;
    use crate::model::live::panel_loader;
    use crate::test_support::{FakeDaemon, followed_commands};

    fn commands() -> (SidebarCommands, Arc<FakeDaemon>) {
        followed_commands(Arc::new(|_| {}), &Arc::default())
    }

    async fn until_folder_listed(
        commands: &SidebarCommands,
        folder: &str,
    ) {
        while commands
            .hub
            .read(|state| !state.panels.listings.contains_key(folder))
        {
            tokio::task::yield_now().await;
        }
    }

    async fn until_listed(commands: &SidebarCommands) {
        while commands.hub.read(|state| state.panels.listings.is_empty()) {
            tokio::task::yield_now().await;
        }
    }

    #[tokio::test]
    async fn unfolding_a_directory_lists_it_once() {
        let (commands, daemon) = commands();
        daemon.ok(
            "GET",
            "/v1/threads/hc/files/tree?path=src",
            r#"[{"name":"m.rs","path":"src/m.rs","type":"file"}]"#,
        );
        commands
            .dispatch(Command::ToggleDirectory("src".into()))
            .unwrap();
        until_listed(&commands).await;
        commands
            .dispatch(Command::ToggleDirectory("src".into()))
            .unwrap();
        commands
            .dispatch(Command::ToggleDirectory("src".into()))
            .unwrap();
        let listed = daemon
            .seen()
            .iter()
            .filter(|call| call.path.contains("path=src"))
            .count();
        assert_eq!(listed, 1);
    }

    #[tokio::test]
    async fn a_folder_opened_in_a_workspace_is_open_again_when_its_chat_is_followed_back() {
        let (commands, daemon) = commands();
        daemon.ok(
            "GET",
            "/v1/threads/hc/files/tree?path=.",
            r#"[{"name":"src","path":"src","type":"directory"}]"#,
        );
        daemon.ok(
            "GET",
            "/v1/threads/hc/files/tree?path=src",
            r#"[{"name":"m.rs","path":"src/m.rs","type":"file"}]"#,
        );
        commands
            .dispatch(Command::ToggleDirectory("src".into()))
            .unwrap();
        until_listed(&commands).await;
        commands
            .hub
            .edit(|state| state.panels.follow(Some("bo".into())));
        commands
            .hub
            .edit(|state| state.panels.follow(Some("hc".into())));
        panel_loader::followed_ask::ask(&commands.hub, (&commands.handle, &commands.outcome));
        until_folder_listed(&commands, "src").await;
        let rows = commands.hub.read(crate::model::sidebar::reads::files);
        let paths: Vec<&str> = rows.iter().map(|row| row.path.as_str()).collect();
        assert_eq!(
            paths,
            ["src", "src/m.rs"],
            "develop keys open folders by workspace"
        );
    }
}
