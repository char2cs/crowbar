use std::collections::{HashMap, HashSet};

use crate::model::live::held::panel_state::asking::Asking;
use crate::model::live::held::panel_state::file_entry::FileEntry;

#[derive(Debug, Clone, Default)]
pub(crate) struct ChatPanel {
    asking: Asking,
    pub(crate) listings: HashMap<String, Vec<FileEntry>>,
    version: u64,
    root_unreadable: bool,
    pub(crate) shut: HashSet<String>,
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
        directory: &str,
        entries: Vec<FileEntry>,
    ) {
        self.listings.insert(directory.to_owned(), entries);
        self.root_unreadable &= !directory.is_empty();
        self.shut.remove(directory);
        self.version += 1;
    }

    pub(crate) fn fail_folder(
        &mut self,
        directory: &str,
    ) {
        self.list(directory, Vec::new());
        self.shut.insert(directory.to_owned());
    }

    pub(crate) fn fail_root(&mut self) {
        self.list("", Vec::new());
        self.root_unreadable = true;
    }

    pub(crate) fn fail_if_empty(&mut self) {
        if self.listings.get("").is_some_and(Vec::is_empty) {
            self.fail_root();
        }
    }

    pub(crate) fn root_unreadable(&self) -> bool {
        self.root_unreadable
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Mutation = fn(&mut ChatPanel);

    const TABLE: &[(&str, Mutation, bool)] = &[
        (
            "asking",
            |panel| {
                panel.ask();
            },
            true,
        ),
        ("waiting for the folder", ChatPanel::wait_for_folder, true),
        ("waiting for nothing", ChatPanel::stop_waiting, false),
        ("listing", |panel| panel.list("", Vec::new()), true),
    ];

    #[test]
    fn the_version_moves_for_what_the_panels_show_and_stands_for_the_rest() {
        for (name, mutation, moves) in TABLE {
            let mut panel = ChatPanel::default();
            let before = panel.version();
            mutation(&mut panel);
            assert_eq!(panel.version() != before, *moves, "{name}");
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
        panel.fail_root();
        assert!(!panel.listing_root() && panel.root_unreadable());
        panel.list("src", Vec::new());
        assert!(
            panel.root_unreadable(),
            "a folder below says nothing of the root"
        );
        panel.list("", Vec::new());
        assert!(!panel.listing_root() && !panel.root_unreadable());
    }
}
