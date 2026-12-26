use panehost::ModalPage;

use crate::shell::dialogs::modal::modal_runner::ModalRun;
use crate::shell::dialogs::modal::pane_modal::PaneModal;

impl PaneModal {
    pub(crate) fn hosting(
        mut self,
        page: ModalPage,
    ) -> Self {
        self.hosting = Some(page);
        self
    }

    pub(crate) fn hosts_a_page(&self) -> bool {
        self.hosting.is_some()
    }

    pub(crate) fn running(
        mut self,
        run: ModalRun,
    ) -> Self {
        self.run = Some(run);
        self
    }

    pub(crate) fn run(&self) -> Option<&ModalRun> {
        self.run.as_ref()
    }

    pub(crate) fn take_run(&mut self) -> Option<ModalRun> {
        self.run.take()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::shell::dialogs::modal::modal_runner::test_support::opening;
    use crate::shell::dialogs::modal::pane_modal::test_support::modal;

    #[test]
    fn a_modal_gives_its_run_up_once() {
        let run = ModalRun::of(&sidebar::RowId::from("f"), &opening(None, None));
        let mut held = modal().running(run.clone());
        assert_eq!(held.take_run(), Some(run));
        assert_eq!(held.take_run(), None);
    }

    #[test]
    fn a_hosted_modal_draws_its_page_in_the_card() {
        let page = ModalPage {
            extension: "git".into(),
            modal: "discard".into(),
            entry: "ui/discard.html".into(),
            params: Vec::new(),
        };
        assert!(!modal().hosts_a_page());
        assert!(modal().hosting(page.clone()).hosts_a_page());
        let shown = modal()
            .hosting(page.clone())
            .visible_card(gpui::size(gpui::px(1280.0), gpui::px(800.0)));
        assert_eq!(shown.modal, Some(page));
    }
}
