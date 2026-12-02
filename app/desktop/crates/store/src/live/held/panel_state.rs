mod asking;
mod expansions;
mod file_entry;
mod ignore_rules;
mod rule_set;
mod statuses;

pub(crate) use expansions::Expansions;
pub(crate) use file_entry::FileEntry;
pub(crate) use statuses::Statuses;

use std::collections::{HashMap, HashSet};

use sidebar::{ChangedFile, Changes};

use crate::live::held::OpenThreads;
use crate::live::held::panel_state::asking::Asking;
use crate::live::held::panel_state::ignore_rules::IgnoreRules;

#[derive(Debug, Clone, Default)]
pub(crate) struct PanelState {
    pub(crate) chat: Option<String>,
    pub(crate) asking: Asking,
    pub(crate) listings: HashMap<String, Vec<FileEntry>>,
    pub(crate) expansions: Expansions,
    pub(crate) statuses: Statuses,
    pub(crate) ignores: IgnoreRules,
    pub(crate) changes: Changes,
    pub(crate) staged: HashSet<String>,
    pub(crate) open_threads: OpenThreads,
    pub(crate) committing: bool,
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

    pub(crate) fn listing_root(&self) -> bool {
        self.asking == Asking::Sent && !self.listings.contains_key("")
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

    pub(crate) fn learn_ignore(
        &mut self,
        chat: &str,
        directory: &str,
        text: &str,
    ) {
        if self.chat.as_deref() == Some(chat) {
            self.ignores.learn(directory, text);
            self.version += 1;
        }
    }

    pub(crate) fn change(
        &mut self,
        chat: &str,
        (working, listed): (Changes, Vec<ChangedFile>),
    ) {
        if self.chat.as_deref() != Some(chat) {
            return;
        }
        self.statuses = working
            .files
            .iter()
            .map(|file| (file.path.clone(), file.status))
            .collect();
        self.changes = Changes {
            files: listed,
            ..working
        };
        self.version += 1;
    }

    pub(crate) fn fail(
        &mut self,
        chat: &str,
        error: String,
    ) {
        if self.chat.as_deref() != Some(chat) {
            return;
        }
        self.statuses = Statuses::default();
        self.staged.clear();
        self.changes = Changes {
            error: Some(error),
            ..Changes::default()
        };
        self.version += 1;
    }

    pub(crate) fn staged_and_threads(
        &mut self,
        chat: &str,
        (staged, open_threads): (HashSet<String>, OpenThreads),
    ) {
        if self.chat.as_deref() == Some(chat) {
            self.staged = staged;
            self.open_threads = open_threads;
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
        (
            "listing the followed chat",
            |panel| panel.list("a", "", Vec::new()),
            true,
        ),
        (
            "learning an ignore of the followed chat",
            |panel| panel.learn_ignore("a", "", "target/"),
            true,
        ),
        (
            "changes of the followed chat",
            |panel| panel.change("a", (Changes::default(), Vec::new())),
            true,
        ),
        (
            "failing the followed chat",
            |panel| panel.fail("a", "unreadable".into()),
            true,
        ),
        (
            "staged and threads of the followed chat",
            |panel| panel.staged_and_threads("a", (HashSet::new(), OpenThreads::default())),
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
        (
            "learning an ignore of a chat that is not followed",
            |panel| panel.learn_ignore("elsewhere", "", "target/"),
            false,
        ),
        (
            "changes of a chat that is not followed",
            |panel| panel.change("elsewhere", (Changes::default(), Vec::new())),
            false,
        ),
        (
            "failing a chat that is not followed",
            |panel| panel.fail("elsewhere", "unreadable".into()),
            false,
        ),
        (
            "staged and threads of a chat that is not followed",
            |panel| panel.staged_and_threads("elsewhere", (HashSet::new(), OpenThreads::default())),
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
