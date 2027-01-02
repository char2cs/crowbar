mod acting;
mod composing;
mod feeding;
mod hearing;
mod page;
mod tabs;
mod wish;

use std::collections::BTreeMap;
use std::rc::Rc;

use codeview::{Parts, Workspace};
use gpui::{App, AppContext as _, Entity, Window};
use sidebar::RowId;
use stage::Page;
use stageview::StageView;
use store::DraftThread;
use threadview::Opened;

use crate::phone::route::keeping::keeper::Keeper;
use crate::phone::route::keeping::tabs::kept_tabs;
use crate::phone::shown::phone_view::work::page::beside::Beside;
use crate::phone::shown::phone_view::work::page::thread_page::standing::Standing;
use crate::phone::shown::phone_view::work::wish::wished::Wished;

#[derive(Debug)]
pub(crate) struct Work {
    pub(crate) desk: Entity<Workspace>,
    pub(super) beside: Beside,
    shown: Option<Standing>,
    wishes: BTreeMap<String, Wished>,
    pub(super) unheard: Vec<(String, String)>,
}

impl Work {
    pub(crate) fn new(
        (parts, keeper): (Parts, &dyn Keeper),
        window: &mut Window,
        cx: &mut App,
    ) -> Self {
        let saved = kept_tabs(keeper);
        let parts = Parts { saved, ..parts };
        let desk = cx.new(|cx| Workspace::new(parts, window, cx));
        let beside = Beside::new(&desk, cx);
        let mut unheard = desk.read(cx).rows();
        unheard.retain(|(_, row)| !DraftThread::is_draft(row));
        Self {
            desk,
            beside,
            shown: None,
            wishes: BTreeMap::default(),
            unheard,
        }
    }

    pub(crate) fn opened(&self) -> Opened {
        let desk = self.desk.clone();
        Rc::new(move |cx| {
            let rows = desk.read(cx).rows().into_iter();
            rows.map(|(_, row)| RowId::from(row)).collect()
        })
    }

    pub(crate) fn keep_the_waiting_place(
        &self,
        stage: &Entity<StageView>,
        cx: &mut App,
    ) {
        page::desk_frame::keep_the_waiting_place((stage, &self.desk), cx);
    }

    pub(crate) fn is_loading(
        &self,
        cx: &App,
    ) -> bool {
        let is_web = self.shown.as_ref().is_some_and(|shown| shown.off.is_none());
        is_web && self.desk.read(cx).is_loading(Page::Thread)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, VisualTestContext, px};

    use sidebar::RowId;

    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::open;

    #[gpui::test]
    fn only_the_page_of_an_open_thread_is_waited_for(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        let view = opened.ear.view.clone();
        let is_loading =
            |cx: &mut VisualTestContext| view.read_with(cx, |view, cx| view.work.is_loading(cx));
        opened.web.end_the_spare();
        opened.settle();
        assert!(!is_loading(&mut opened.window), "nobody looks at it");
        opened.hear_outcome("chat");
        assert!(is_loading(&mut opened.window));
        opened.load();
        assert!(!is_loading(&mut opened.window));
    }

    #[gpui::test]
    fn a_thread_with_tabs_is_an_open_one(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        let view = opened.ear.view.clone();
        let rows =
            |cx: &mut VisualTestContext| view.read_with(cx, |view, cx| (view.work.opened())(cx));
        assert!(rows(&mut opened.window).is_empty());
        opened.hear_outcome("chat");
        opened.settle();
        assert_eq!(rows(&mut opened.window), [RowId::from("chat")].into());
    }
}
