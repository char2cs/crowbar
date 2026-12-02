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

    #[test]
    fn every_mutation_of_what_the_panels_show_moves_the_version() {
        let mutations: [Mutation; 9] = [
            |panel| panel.follow(Some("b".into())),
            |panel| drop(panel.ask()),
            |panel| panel.list("b", "", Vec::new()),
            |panel| panel.learn_ignore("b", "", "target/"),
            |panel| panel.change("b", (Changes::default(), Vec::new())),
            |panel| panel.fail("b", "unreadable".into()),
            |panel| panel.staged_and_threads("b", (HashSet::new(), OpenThreads::default())),
            |panel| panel.expansions.of_mut("w").clear(),
            |panel| {
                panel.expansions.toggle("w", "src");
            },
        ];
        let mut panel = following("a");
        for (nth, mutation) in mutations.iter().enumerate() {
            let before = panel.version();
            mutation(&mut panel);
            assert_ne!(panel.version(), before, "mutation {nth}");
        }
    }

    #[test]
    fn a_report_for_a_chat_that_is_not_followed_leaves_the_version() {
        let mutations: [Mutation; 5] = [
            |panel| panel.follow(Some("a".into())),
            |panel| panel.list("elsewhere", "", Vec::new()),
            |panel| panel.learn_ignore("elsewhere", "", "target/"),
            |panel| panel.change("elsewhere", (Changes::default(), Vec::new())),
            |panel| panel.fail("elsewhere", "unreadable".into()),
        ];
        let mut panel = following("a");
        let before = panel.version();
        for mutation in &mutations {
            mutation(&mut panel);
        }
        panel.staged_and_threads("elsewhere", (HashSet::new(), OpenThreads::default()));
        assert_eq!(panel.version(), before);
    }

    #[test]
    fn following_another_chat_keeps_the_version_climbing_over_the_kept_expansions() {
        let mut panel = following("a");
        panel.expansions.toggle("w", "src");
        let before = panel.version();
        panel.follow(Some("b".into()));
        assert!(panel.version() > before);
        assert!(panel.expansions.contains("w", "src"));
    }

    #[test]
    fn following_another_chat_forgets_the_listings_but_the_same_one_keeps_them() {
        let mut panel = PanelState::default();
        panel.follow(Some("a".into()));
        panel.listings.insert(String::new(), Vec::new());
        panel.follow(Some("a".into()));
        assert_eq!(panel.listings.len(), 1);
        panel.follow(Some("b".into()));
        assert!(panel.listings.is_empty());
    }
}
