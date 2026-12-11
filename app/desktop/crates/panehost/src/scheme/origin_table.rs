pub(super) mod assignment;

use std::collections::HashMap;
use std::sync::{Arc, Mutex, MutexGuard, PoisonError};

use crate::scheme::origin_table::assignment::Assignment;

#[derive(Debug, Clone, Default)]
pub struct OriginTable {
    entries: Arc<Mutex<HashMap<webview::Id, Assignment>>>,
}

impl OriginTable {
    pub fn set(
        &self,
        view: webview::Id,
        assignment: Assignment,
    ) {
        self.lock().insert(view, assignment);
    }

    pub fn remove(
        &self,
        view: webview::Id,
    ) {
        self.lock().remove(&view);
    }

    #[must_use]
    pub fn get(
        &self,
        view: webview::Id,
    ) -> Option<Assignment> {
        self.lock().get(&view).cloned()
    }

    fn lock(&self) -> MutexGuard<'_, HashMap<webview::Id, Assignment>> {
        self.entries.lock().unwrap_or_else(PoisonError::into_inner)
    }
}

#[cfg(test)]
mod tests {
    use protocol::{ExtensionId, HostId, PaneId, PaneOrigin};
    use webview::ParentWindow;

    use super::*;
    use crate::test_support::blank_config;

    fn view_ids(count: usize) -> Vec<webview::Id> {
        let host = webview::Host::with_platform(std::rc::Rc::new(webview::MockPlatform::default()));
        (0..count)
            .map(|_| {
                let config = blank_config(webview::Kind::Core);
                host.create_in(ParentWindow::X11(1), config).unwrap().id()
            })
            .collect()
    }

    fn view_id() -> webview::Id {
        view_ids(1)[0]
    }

    fn assignment(origin: PaneOrigin) -> Assignment {
        Assignment {
            pane: PaneId::new("p1").unwrap(),
            origin,
            host: HostId::new("local").unwrap(),
        }
    }

    #[test]
    fn set_replace_and_remove() {
        let table = OriginTable::default();
        let id = view_id();
        assert_eq!(table.get(id), None, "unknown view");
        table.set(id, assignment(PaneOrigin::Core));
        let git = assignment(PaneOrigin::Extension(ExtensionId::new("git").unwrap()));
        table.set(id, git.clone());
        assert_eq!(table.get(id), Some(git), "replaced");
        table.remove(id);
        assert_eq!(table.get(id), None, "removed");
    }

    #[test]
    fn clones_share_the_same_entries() {
        let table = OriginTable::default();
        let copy = table.clone();
        let id = view_id();
        copy.set(id, assignment(PaneOrigin::Core));
        assert!(table.get(id).is_some(), "visible through the other clone");
    }

    #[test]
    fn each_view_keeps_the_host_it_was_stamped_with() {
        let table = OriginTable::default();
        let git = PaneOrigin::Extension(ExtensionId::new("git").unwrap());
        let cases = [
            (PaneOrigin::Core, "local"),
            (git.clone(), "local"),
            (git, "build-box"),
        ];
        let views = view_ids(cases.len());
        for (view, (origin, host)) in views.iter().zip(&cases) {
            let mut stamped = assignment(origin.clone());
            stamped.host = HostId::new(*host).unwrap();
            table.set(*view, stamped);
        }
        let hosts: Vec<String> = views
            .iter()
            .filter_map(|view| table.get(*view))
            .map(|found| found.host.to_string())
            .collect();
        assert_eq!(hosts, ["local", "local", "build-box"]);
    }
}
