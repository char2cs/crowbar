use std::rc::Rc;

use codeview::{CodePage, FilesPage, Workspace};
use gpui::{App, AppContext as _, Entity};
use sheet::Face;
use stage::Page;
use stageview::{Body, WebPage, Words};

use crate::phone::shown::phone_view::work::page::desk_frame::DeskFrame;

pub(super) type Top = (Words, Vec<Face>);

#[derive(Debug)]
pub(crate) struct Beside {
    pub(crate) code: Entity<CodePage>,
    pub(crate) files: Entity<FilesPage>,
    pub(super) top: Option<Top>,
    holes: [Entity<WebPage>; 2],
}

impl Beside {
    pub(crate) fn new(
        desk: &Entity<Workspace>,
        cx: &mut App,
    ) -> Self {
        let holes = [Page::Code, Page::Files].map(|page| {
            let frame = Rc::new(DeskFrame(desk.clone(), page));
            cx.new(|_| WebPage::new(frame))
        });
        let [in_code, in_files] = holes.clone();
        Self {
            code: cx.new(|cx| CodePage::new(desk.clone(), in_code.into(), cx)),
            files: cx.new(|cx| FilesPage::new(desk.clone(), in_files.into(), cx)),
            top: None,
            holes,
        }
    }

    pub(super) fn bodies(&self) -> [Body; 2] {
        let [in_code, in_files] = self.holes.clone();
        [
            Body::Around(self.code.clone().into(), in_code),
            Body::Around(self.files.clone().into(), in_files),
        ]
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};

    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::open;

    const CHIPS: &str = r#"{"kind":"slot.thread-header.chips","items":[{"extensionId":"git","segments":[{"text":"main","tone":"neutral"}],"action":"git.openReview"}]}"#;

    #[gpui::test]
    fn a_page_in_a_tab_is_seen_while_the_code_is(cx: &mut TestAppContext) {
        let mut route = Route::default();
        route.enter_host("local");
        route.open_thread(("inv", "chat"));
        let mut opened = open(cx, (route, px(402.0)));
        let chat = opened.web.shown();
        opened.web.give(CHIPS);
        opened.change();
        opened.press("title-thread");
        opened.settle();
        let review = opened.web.shown();
        assert!(review.is_some() && review != chat);
        opened.press("back-code");
        opened.settle();
        assert_eq!(opened.web.shown(), chat);
    }
}
