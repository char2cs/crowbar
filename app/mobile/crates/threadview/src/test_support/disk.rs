use std::cell::RefCell;
use std::collections::HashMap;

use sidebar::HostId;
use store::{BrowseEntry, EntryKind, FolderListing};

use crate::catalog::folders::Folders;

#[derive(Default)]
pub(crate) struct Disk {
    listings: RefCell<HashMap<String, FolderListing>>,
    pub(crate) asked: RefCell<Vec<String>>,
}

impl Disk {
    pub(crate) fn holds(
        &self,
        path: &str,
        folders: &[&str],
    ) {
        let entries = folders.iter().map(|name| BrowseEntry {
            name: (*name).to_owned(),
            path: format!("{}/{name}", path.trim_end_matches('/')),
            kind: EntryKind::Folder,
        });
        self.keep(path, FolderListing::Loaded(entries.collect()));
    }

    pub(crate) fn refuses(
        &self,
        path: &str,
        reason: &str,
    ) {
        self.keep(path, FolderListing::Failed(reason.to_owned()));
    }

    fn keep(
        &self,
        path: &str,
        listing: FolderListing,
    ) {
        self.listings.borrow_mut().insert(path.to_owned(), listing);
    }
}

impl Folders for Disk {
    fn listing(
        &self,
        _: &HostId,
        path: &str,
    ) -> Option<FolderListing> {
        self.listings.borrow().get(path).cloned()
    }

    fn ask(
        &self,
        _: &HostId,
        path: &str,
    ) {
        self.asked.borrow_mut().push(path.to_owned());
    }
}
