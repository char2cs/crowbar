mod asking;
mod expansions;
mod file_entry;

pub(crate) use expansions::Expansions;
pub(crate) use file_entry::FileEntry;

use std::collections::HashMap;

use crate::model::live::held::panel_state::asking::Asking;

#[derive(Debug, Clone, Default)]
pub(crate) struct PanelState {
    pub(crate) chat: Option<String>,
    pub(crate) asking: Asking,
    pub(crate) listings: HashMap<String, Vec<FileEntry>>,
    pub(crate) expansions: Expansions,
    version: u64,
}

impl PanelState {
    pub(crate) fn version(&self) -> u64 {
        self.version + self.expansions.version()
    }

    pub(crate) fn follow(
        &mut self,
        chat: Option<String>,
    ) {
        if self.chat == chat {
            return;
        }
        *self = Self {
            chat,
            expansions: std::mem::take(&mut self.expansions),
            version: self.version + 1,
            ..Self::default()
        };
    }

    pub(crate) fn ask(&mut self) -> Option<String> {
        if self.asking == Asking::Sent {
            return None;
        }
        let chat = self.chat.clone()?;
        self.asking = Asking::Sent;
        self.version += 1;
        Some(chat)
    }

    pub(crate) fn wait_for_folder(&mut self) {
        self.turn(Asking::NotYet, Asking::AwaitingFolder);
    }

    pub(crate) fn stop_waiting(&mut self) {
        self.turn(Asking::AwaitingFolder, Asking::NotYet);
    }

    fn turn(
        &mut self,
        from: Asking,
        to: Asking,
    ) {
        if self.asking == from {
            self.asking = to;
            self.version += 1;
        }
    }

    pub(crate) fn listing_root(&self) -> bool {
        self.asking != Asking::NotYet && !self.listings.contains_key("")
    }

    pub(crate) fn list(
        &mut self,
        chat: &str,
        directory: &str,
        entries: Vec<FileEntry>,
    ) {
        if self.chat.as_deref() == Some(chat) {
            self.listings.insert(directory.to_owned(), entries);
            self.version += 1;
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Mutation = fn(&mut PanelState);

    fn following(chat: &str) -> PanelState {
        let mut panel = PanelState::default();
        panel.follow(Some(chat.into()));
        panel
    }

    const TABLE: &[(&str, Mutation, bool)] = &[
        (
            "following another chat",
            |panel| panel.follow(Some("b".into())),
            true,
        ),
        ("asking", |panel| drop(panel.ask()), true),
        ("waiting for the folder", PanelState::wait_for_folder, true),
        ("waiting for nothing", PanelState::stop_waiting, false),
        (
            "listing the followed chat",
            |panel| panel.list("a", "", Vec::new()),
            true,
        ),
        (
            "clearing an expansion",
            |panel| panel.expansions.of_mut("w").clear(),
            true,
        ),
        (
            "toggling an expansion",
            |panel| {
                panel.expansions.toggle("w", "src");
            },
            true,
        ),
        (
            "following the same chat",
            |panel| panel.follow(Some("a".into())),
            false,
        ),
        (
            "listing a chat that is not followed",
            |panel| panel.list("elsewhere", "", Vec::new()),
            false,
        ),
    ];

    #[test]
    fn the_version_moves_for_what_the_panels_show_and_stands_for_the_rest() {
        for (name, mutation, moves) in TABLE {
            let mut panel = following("a");
            let before = panel.version();
            mutation(&mut panel);
            assert_eq!(panel.version() != before, *moves, "{name}");
        }
    }

    #[test]
    fn following_another_chat_forgets_the_listings_and_keeps_the_expansions() {
        let mut panel = following("a");
        panel.expansions.toggle("w", "src");
        panel.listings.insert(String::new(), Vec::new());
        panel.follow(Some("a".into()));
        assert_eq!(panel.listings.len(), 1);
        panel.follow(Some("b".into()));
        assert!(panel.listings.is_empty());
        assert!(panel.expansions.contains("w", "src"));
    }
}
