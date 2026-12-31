use std::cell::RefCell;
use std::collections::HashMap;
use std::rc::Rc;
use std::sync::Arc;

use sidebar::HostId;
use store::{ChangeSignal, FolderBrowse, FolderListing, Store};
use threadview::Folders;

type Opened = RefCell<HashMap<HostId, Arc<FolderBrowse>>>;

pub struct HostFolders {
    pub store: Rc<Store>,
    pub signal: ChangeSignal,
    pub opened: Opened,
}

impl HostFolders {
    fn on(
        &self,
        host: &HostId,
    ) -> Option<Arc<FolderBrowse>> {
        let held = self.opened.borrow().get(host).cloned();
        held.or_else(|| self.open(host))
    }

    fn open(
        &self,
        host: &HostId,
    ) -> Option<Arc<FolderBrowse>> {
        let signal = Arc::clone(&self.signal);
        let opened = self.store.folder_browse_on(host.as_str(), signal);
        let opened = opened.inspect_err(|error| tracing::warn!(%error, "no folders to read"));
        let opened = opened.ok()?;
        self.opened
            .borrow_mut()
            .insert(host.clone(), Arc::clone(&opened));
        Some(opened)
    }
}

impl std::fmt::Debug for HostFolders {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("HostFolders")
            .finish_non_exhaustive()
    }
}

impl Folders for HostFolders {
    fn listing(
        &self,
        host: &HostId,
        path: &str,
    ) -> Option<FolderListing> {
        self.opened.borrow().get(host)?.listing(path)
    }

    fn ask(
        &self,
        host: &HostId,
        path: &str,
    ) {
        let Some(folders) = self.on(host) else {
            return;
        };
        folders.request(path);
        folders.retry(path);
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::phone::shown::test_support::linked::{Linked, linked};

    const ROOT: &str = r#"[{"name":"srv","path":"/srv","isDir":true}]"#;
    const REFUSAL: &str = r#"{"success":false,"error":"no access"}"#;
    const PATH: &str = "/v1/system/browse?path=/";

    fn settled(
        linked: &Linked,
        folders: &HostFolders,
        host: &HostId,
    ) -> Option<FolderListing> {
        let is_read = |listing: &FolderListing| listing != &FolderListing::Loading;
        while !folders.listing(host, "/").as_ref().is_some_and(is_read) {
            linked.hear_a_change();
        }
        folders.listing(host, "/")
    }

    #[test]
    fn a_folder_is_read_once_and_asked_for_again_only_after_an_error() {
        let linked = linked(&["studio"]);
        let folders = HostFolders {
            store: Rc::clone(&linked.store),
            signal: linked.inbox.signal(),
            opened: RefCell::default(),
        };
        let (studio, unpaired) = (HostId::from("studio"), HostId::from("unpaired"));
        let settled = || settled(&linked, &folders, &studio);
        linked.daemon.answer(("GET", PATH), 403, REFUSAL);
        assert_eq!(folders.listing(&studio, "/"), None);
        folders.ask(&studio, "/");
        let refused = Some(FolderListing::Failed("no access".to_owned()));
        assert_eq!(settled(), refused);
        linked.daemon.ok("GET", PATH, ROOT);
        folders.ask(&studio, "/");
        let Some(FolderListing::Loaded(entries)) = settled() else {
            panic!("the folder is read");
        };
        assert_eq!(entries[0].path, "/srv");
        folders.ask(&studio, "/");
        folders.ask(&unpaired, "/");
        let seen = linked.daemon.seen();
        assert_eq!(seen.iter().filter(|call| call.path == PATH).count(), 2);
    }
}
