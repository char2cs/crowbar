use std::collections::BTreeMap;

use protocol::PaneId;

#[derive(Debug, Default)]
pub(crate) struct ClickedPanes {
    by_extension: BTreeMap<String, PaneId>,
}

impl ClickedPanes {
    pub(crate) fn clicked(
        &mut self,
        extension: &str,
        pane: &PaneId,
    ) {
        self.by_extension.insert(extension.to_owned(), pane.clone());
    }

    pub(crate) fn answered(
        &mut self,
        extension: &str,
    ) -> Option<PaneId> {
        self.by_extension.remove(extension)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_follow_up_goes_to_the_pane_of_the_latest_click_of_its_extension_and_only_once() {
        let first = PaneId::new("p1").unwrap();
        let second = PaneId::new("p2").unwrap();
        let mut clicks = ClickedPanes::default();
        clicks.clicked("draw", &first);
        clicks.clicked("draw", &second);
        clicks.clicked("git", &first);
        assert_eq!(clicks.answered("draw"), Some(second));
        assert_eq!(clicks.answered("draw"), None);
        assert_eq!(clicks.answered("git"), Some(first));
    }
}
