use std::collections::HashMap;
use std::sync::{Arc, Mutex, MutexGuard, PoisonError};

use protocol::{ExtensionId, HostId};

use crate::catalog::registry::ide_tab::IdeTab;

type Held = HashMap<HostId, Vec<IdeTab>>;

#[derive(Debug, Clone, Default)]
pub struct IdeTabs {
    held: Arc<Mutex<Held>>,
}

impl IdeTabs {
    pub fn declare(
        &self,
        host: &HostId,
        tabs: impl IntoIterator<Item = IdeTab>,
    ) {
        self.lock().insert(host.clone(), tabs.into_iter().collect());
    }

    #[must_use]
    pub fn declared(
        &self,
        host: &HostId,
    ) -> bool {
        self.lock().contains_key(host)
    }

    #[must_use]
    pub fn of(
        &self,
        host: &HostId,
    ) -> Vec<IdeTab> {
        self.lock().get(host).cloned().unwrap_or_default()
    }

    #[must_use]
    pub fn find(
        &self,
        host: &HostId,
        (extension, tab): (&ExtensionId, &str),
    ) -> Option<IdeTab> {
        let held = self.lock();
        let tabs = held.get(host)?;
        tabs.iter()
            .find(|found| &found.extension == extension && found.id == tab)
            .cloned()
    }

    #[must_use]
    pub fn opened_by(
        &self,
        host: &HostId,
        command: &str,
    ) -> Option<IdeTab> {
        let held = self.lock();
        let tabs = held.get(host)?;
        tabs.iter()
            .find(|found| found.opened_by.iter().any(|id| id == command))
            .cloned()
    }

    fn lock(&self) -> MutexGuard<'_, Held> {
        self.held.lock().unwrap_or_else(PoisonError::into_inner)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::catalog::install::offer::Offer;

    fn tab(
        extension: &str,
        id: &str,
        offer: &str,
        opened_by: &[&str],
    ) -> IdeTab {
        IdeTab {
            extension: ExtensionId::new(extension).unwrap(),
            id: id.to_owned(),
            title: "Review".to_owned(),
            entry: "ui/index.html#review".to_owned(),
            offer: Offer::parse(&[offer.to_owned()]),
            opened_by: opened_by.iter().map(ToString::to_string).collect(),
        }
    }

    fn host(name: &str) -> HostId {
        HostId::new(name).unwrap()
    }

    #[test]
    fn declared_tabs_belong_to_their_host_and_a_redeclaration_replaces_them() {
        let tabs = IdeTabs::default();
        let (local, remote) = (host("local"), host("build-box"));
        let git = ExtensionId::new("git").unwrap();
        assert!(!tabs.declared(&local), "nothing read yet");
        tabs.declare(
            &local,
            [tab("git", "review", "thread", &["git.openReview"])],
        );
        tabs.declare(&remote, []);
        assert!(tabs.declared(&remote), "an empty host is still read");
        assert!(tabs.find(&local, (&git, "review")).is_some(), "found");
        assert!(tabs.find(&local, (&git, "other")).is_none(), "unknown tab");
        assert!(tabs.find(&remote, (&git, "review")).is_none(), "other host");
        let opener = tabs
            .opened_by(&local, "git.openReview")
            .map(|found| found.id);
        assert_eq!(opener.as_deref(), Some("review"), "by command");
        assert!(
            tabs.opened_by(&local, "git.other").is_none(),
            "unknown command"
        );
        tabs.declare(&local, []);
        assert!(tabs.of(&local).is_empty(), "disabled extension is gone");
    }
}
