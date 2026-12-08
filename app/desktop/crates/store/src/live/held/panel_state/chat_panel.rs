use std::collections::{HashMap, HashSet};

use sidebar::{ChangedFile, Changes};

use crate::live::held::OpenThreads;
use crate::live::held::panel_state::asking::Asking;
use crate::live::held::panel_state::file_entry::FileEntry;
use crate::live::held::panel_state::ignore_rules::IgnoreRules;
use crate::live::held::panel_state::statuses::Statuses;

#[derive(Debug, Clone, Default)]
pub(crate) struct ChatPanel {
    asking: Asking,
    pub(crate) listings: HashMap<String, Vec<FileEntry>>,
    pub(crate) statuses: Statuses,
    pub(crate) ignores: IgnoreRules,
    pub(crate) changes: Changes,
    pub(crate) staged: HashSet<String>,
    pub(crate) open_threads: OpenThreads,
    version: u64,
}

impl ChatPanel {
    pub(crate) fn version(&self) -> u64 {
        self.version
    }

    pub(crate) fn asked(&self) -> bool {
        self.asking == Asking::Sent
    }

    pub(crate) fn ask(&mut self) -> bool {
        if self.asking == Asking::Sent {
            return false;
        }
        self.asking = Asking::Sent;
        self.version += 1;
        true
    }

    pub(crate) fn listing_root(&self) -> bool {
        self.asking == Asking::Sent && !self.listings.contains_key("")
    }

    pub(crate) fn list(
        &mut self,
        directory: &str,
        entries: Vec<FileEntry>,
    ) {
        self.listings.insert(directory.to_owned(), entries);
        self.version += 1;
    }

    pub(crate) fn learn_ignore(
        &mut self,
        directory: &str,
        text: &str,
    ) {
        self.ignores.learn(directory, text);
        self.version += 1;
    }

    pub(crate) fn change(
        &mut self,
        (working, listed): (Changes, Vec<ChangedFile>),
    ) {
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
        error: String,
    ) {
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
        (staged, open_threads): (HashSet<String>, OpenThreads),
    ) {
        self.staged = staged;
        self.open_threads = open_threads;
        self.version += 1;
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Mutation = fn(&mut ChatPanel);

    const MOVES: &[(&str, Mutation)] = &[
        ("asking", |panel| {
            panel.ask();
        }),
        ("listing", |panel| panel.list("", Vec::new())),
        ("learning an ignore", |panel| {
            panel.learn_ignore("", "target/");
        }),
        ("changes", |panel| {
            panel.change((Changes::default(), Vec::new()));
        }),
        ("failing", |panel| panel.fail("unreadable".into())),
        ("staged and threads", |panel| {
            panel.staged_and_threads((HashSet::new(), OpenThreads::default()));
        }),
    ];

    #[test]
    fn every_edit_moves_the_version() {
        for (name, mutation) in MOVES {
            let mut panel = ChatPanel::default();
            let before = panel.version();
            mutation(&mut panel);
            assert_ne!(panel.version(), before, "{name}");
        }
    }

    #[test]
    fn the_root_is_asked_for_once_and_loads_until_listed() {
        let mut panel = ChatPanel::default();
        assert!(!panel.listing_root() && !panel.asked(), "not asked yet");
        assert!(panel.ask(), "the first ask goes out");
        assert!(panel.asked());
        assert!(!panel.ask(), "and only the first");
        assert!(panel.listing_root());
        panel.list("", Vec::new());
        assert!(!panel.listing_root());
    }
}
