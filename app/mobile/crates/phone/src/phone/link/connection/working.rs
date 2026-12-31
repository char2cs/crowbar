use std::path::Path;
use std::rc::Rc;
use std::sync::Arc;

use codeview::{Choices, Parts};
use daemonapi::CORE_ORIGIN;
use editor::{DiskDraftFile, Drafts};
use editorview::ChatReads;
use gpui::Entity;
use layout::Layout;
use panehost::PaneHost;
use protocol::{DaemonTransport, HostId};
use ptysession::TerminalSessions;
use sidebar::{HostChoice as _, HostTone};
use store::{Follower, Store};
use terminalview::ChatHosts;
use tokio::runtime::Handle;
use ui::ToastQueue;
use webview::ParentWindow;

use crate::phone::boot::places;
use crate::phone::link::connection::Connection;
use crate::phone::link::connection::page_host::THIS_PHONE;
use crate::phone::link::error::Result;

type Line = (Arc<dyn DaemonTransport>, Handle);

const DRAFTS_FILE: &str = "drafts.json";

impl Connection {
    pub fn parts(
        &self,
        pages: (PaneHost, ParentWindow),
        state: &Path,
        toasts: Entity<ToastQueue>,
    ) -> Result<Parts> {
        let file = DiskDraftFile::at(state.join(DRAFTS_FILE));
        let (drafts, unread) = Drafts::open(Box::new(file));
        if let Some(error) = unread {
            tracing::warn!(%error, "the unsaved drafts of the last run could not be read");
        }
        let line = (Arc::clone(&self.daemons), self.runtime.handle().clone());
        parts((&self.store, line), (drafts, pages), toasts)
    }
}

pub(crate) fn parts(
    (store, line): (&Rc<Store>, Line),
    held: (Drafts, (PaneHost, ParentWindow)),
    toasts: Entity<ToastQueue>,
) -> Result<Parts> {
    let (drafts, pages) = held;
    let phone = HostId::new(THIS_PHONE).map_err(panehost::Error::from)?;
    let sessions = TerminalSessions::new(line.0, phone, line.1, CORE_ORIGIN);
    let owner = Rc::clone(store);
    Ok(Parts {
        folder: Rc::new(store.view(Follower::MAIN)),
        work: Rc::new(store.commands(Follower::MAIN)),
        documents: Rc::new(store.documents()),
        reads: ChatReads::of(store),
        drafts,
        terminals: (sessions, ChatHosts::of(store)),
        pages,
        is_online: Rc::new(move |thread| is_online(&owner, thread)),
        toasts,
        choices: Choices::default(),
        shared: places::shared_dir(&std::env::temp_dir()),
        saved: Layout::default(),
    })
}

fn is_online(
    store: &Store,
    thread: &str,
) -> bool {
    let host = store.chat_host(thread);
    let hosts = store.view(Follower::MAIN).hosts();
    hosts.iter().any(|listed| {
        let is_it = host.as_deref() == Some(listed.id.as_str());
        is_it && listed.state.tone() == HostTone::Online
    })
}

#[cfg(test)]
mod tests {
    use gpui::{AppContext as _, TestAppContext};
    use ui::ToastPlacement;

    use super::*;
    use crate::phone::shown::test_support::linked::started;
    use crate::phone::shown::test_support::web::Web;

    #[gpui::test]
    fn a_host_that_is_away_is_not_online_for_its_threads(cx: &mut TestAppContext) {
        let connection = started(&["studio"]);
        let toasts = cx.new(|_| ToastQueue::new(ToastPlacement::default()));
        let pages = (Web::default().host(), ParentWindow::X11(1));
        let state = Path::new("/nonexistent-crowbar-home");
        let parts = connection.parts(pages, state, toasts).unwrap();
        assert!(!(parts.is_online)("a thread"));
        assert_eq!(parts.saved, Layout::default());
    }
}
