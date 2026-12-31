use gpui::App;

use crate::phone::route::keeping::tabs::keep_tabs;
use crate::phone::shown::phone_view::PhoneView;

impl PhoneView {
    pub(crate) fn keep_the_tabs(
        &self,
        cx: &App,
    ) {
        match self.work.desk.read(cx).save() {
            Ok(tabs) => keep_tabs(&*self.ports.keeper, tabs),
            Err(error) => tracing::warn!(%error, "the tabs could not be written down"),
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use layout::PaneInstance;
    use stage::Page;
    use store::footer::Mode;
    use store::{DraftThread, Outcome};

    use super::*;
    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{Opened, open};

    const LEAVE: &str = r#"{"kind":"leave"}"#;

    fn panes_of(opened: &Opened) -> Vec<PaneInstance> {
        let panes = |view: &PhoneView, cx: &App| {
            let layout = view.work.desk.read(cx).layout();
            let panes = layout.pane_ids().filter_map(|pane| layout.pane(&pane));
            panes.cloned().collect()
        };
        opened.ear.view.read_with(&opened.window, panes)
    }

    #[gpui::test]
    fn the_app_that_ios_ended_starts_with_the_thread_and_its_tabs(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.hear_outcome("chat");
        opened.settle();
        let desk = opened
            .ear
            .view
            .read_with(&opened.window, |view, _| view.work.desk.clone());
        desk.update(&mut opened.window, |desk, cx| desk.open_file("a.rs", cx));
        opened.settle();
        opened.tell(LEAVE);
        let again = opened.open_again(cx);
        assert_eq!(panes_of(&again), panes_of(&opened));
        assert_eq!(again.route().thread_id(), Some("chat"));
        assert_eq!(panes_of(&again).len(), 2, "the chat and a file");
    }

    #[gpui::test]
    fn a_new_thread_that_was_not_sent_is_there_again(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        let draft = DraftThread {
            id: "draft-1".to_owned(),
            space: "inv".to_owned(),
            folder: "demo".to_owned(),
            parent: String::new(),
            mode: Mode::New,
        };
        opened.send(Outcome::OpenDraft(draft.clone()));
        opened.settle();
        opened.tell(LEAVE);
        let mut again = opened.open_again(cx);
        again.settle();
        assert_eq!(again.standing().0, Page::Thread);
        let asked = again.web.asked_for.borrow().clone();
        assert_eq!(asked.expect("the places").1, draft);
    }
}
