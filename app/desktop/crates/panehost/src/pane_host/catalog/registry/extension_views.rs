mod extension_view;

pub use extension_view::{EXTENSION_PARAM, ExtensionView, VIEW_PARAM};

use std::collections::HashMap;
use std::sync::{Arc, Mutex, MutexGuard, PoisonError};

use protocol::{ExtensionId, HostId};

use crate::pane_host::catalog::view_scope::ViewScope;

type Held = HashMap<HostId, Vec<ExtensionView>>;

#[derive(Debug, Clone, Default)]
pub struct ExtensionViews {
    held: Arc<Mutex<Held>>,
}

impl ExtensionViews {
    pub fn declare(
        &self,
        host: &HostId,
        views: impl IntoIterator<Item = ExtensionView>,
    ) {
        self.lock()
            .insert(host.clone(), views.into_iter().collect());
    }

    #[must_use]
    pub fn of(
        &self,
        host: &HostId,
    ) -> Vec<ExtensionView> {
        self.lock().get(host).cloned().unwrap_or_default()
    }

    #[must_use]
    pub fn find(
        &self,
        host: &HostId,
        (extension, view): (&ExtensionId, &str),
    ) -> Option<ExtensionView> {
        let held = self.lock();
        let views = held.get(host)?;
        views
            .iter()
            .find(|found| &found.extension == extension && found.id == view)
            .cloned()
    }

    #[must_use]
    pub fn of_scope(
        &self,
        host: &HostId,
        (extension, scope): (&ExtensionId, ViewScope),
    ) -> Option<ExtensionView> {
        let held = self.lock();
        let views = held.get(host)?;
        views
            .iter()
            .find(|found| &found.extension == extension && found.scope == scope)
            .cloned()
    }

    fn lock(&self) -> MutexGuard<'_, Held> {
        self.held.lock().unwrap_or_else(PoisonError::into_inner)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn view(
        extension: &str,
        id: &str,
        scope: ViewScope,
    ) -> ExtensionView {
        ExtensionView {
            extension: ExtensionId::new(extension).unwrap(),
            id: id.to_owned(),
            entry: format!("ui/index.html#{id}"),
            scope,
        }
    }

    fn host(name: &str) -> HostId {
        HostId::new(name).unwrap()
    }

    #[test]
    fn declared_views_belong_to_their_host_and_a_redeclaration_replaces_them() {
        let views = ExtensionViews::default();
        let (local, remote) = (host("local"), host("build-box"));
        let dw = ExtensionId::new("dw").unwrap();
        assert!(views.of(&local).is_empty(), "nothing read yet");
        views.declare(
            &local,
            [
                view("dw", "board", ViewScope::Folder),
                view("dw", "run", ViewScope::Thread),
            ],
        );
        assert!(views.find(&local, (&dw, "board")).is_some(), "found");
        assert!(views.find(&local, (&dw, "other")).is_none(), "unknown view");
        assert!(views.find(&remote, (&dw, "board")).is_none(), "other host");
        let thread = views
            .of_scope(&local, (&dw, ViewScope::Thread))
            .map(|found| found.id);
        assert_eq!(thread.as_deref(), Some("run"), "by scope");
        views.declare(&local, []);
        assert!(views.of(&local).is_empty(), "disabled extension is gone");
    }
}
