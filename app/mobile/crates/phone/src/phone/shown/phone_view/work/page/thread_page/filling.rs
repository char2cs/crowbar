use std::rc::Rc;

use gpui::{AppContext as _, Context};
use sheet::Face;
use stage::Page;
use stageview::{Body, Filling, Header, Title, WebPage, Words};
use store::extensions::ViewTarget;
use ui::IconName;

use crate::phone::shown::phone_view::PhoneView;
use crate::phone::shown::phone_view::work::page::desk_frame::DeskFrame;
use crate::phone::shown::phone_view::work::page::own::off_page::OffPage;
use crate::phone::shown::phone_view::work::page::thread_page::standing::Standing;

pub(crate) const TO_THE_CODE: &str = "open-code";
const FILES_AND_TERMINAL: &str = "Files and terminal";

impl PhoneView {
    pub(super) fn stand_on_the_page(
        &mut self,
        (thread, words): (&str, Words),
        off: Option<&ViewTarget>,
        cx: &mut Context<'_, Self>,
    ) {
        let was = self.work.shown.take();
        let was = was.filter(|was| was.thread == thread && was.off.as_ref() == off);
        let is_same = was.as_ref().is_some_and(|was| was.words == words);
        let body = was.map(|was| was.body);
        let body = body.unwrap_or_else(|| self.fresh_body(off, cx));
        self.work.shown = Some(Standing {
            thread: thread.to_owned(),
            words: words.clone(),
            off: off.cloned(),
            body: body.clone(),
        });
        if is_same {
            return;
        }
        let to_the_code = Face::new((TO_THE_CODE, FILES_AND_TERMINAL), IconName::Code);
        let to_the_code = off.is_none().then_some(to_the_code);
        let filling = Filling {
            header: Some(header(words, to_the_code)),
            body,
            ..Filling::default()
        };
        self.stage
            .update(cx, |stage, cx| stage.fill(Page::Thread, filling, cx));
    }

    fn fresh_body(
        &self,
        off: Option<&ViewTarget>,
        cx: &mut Context<'_, Self>,
    ) -> Body {
        if let Some(off) = off {
            let phone = cx.weak_entity();
            return Body::View(cx.new(|_| OffPage::new(off, phone)).into());
        }
        let frame = Rc::new(DeskFrame(self.work.desk.clone(), Page::Thread));
        Body::Web(cx.new(|_| WebPage::new(frame)))
    }

    pub(super) fn empty_the_page(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if self.work.shown.take().is_none() {
            return;
        }
        self.stage.update(cx, |stage, cx| {
            stage.fill(Page::Thread, Filling::default(), cx);
        });
    }
}

fn header(
    words: Words,
    button: Option<Face>,
) -> Header {
    let named = Some(words).filter(|words| !words.name.is_empty());
    let title = named.map_or(Title::Blank, Title::Words);
    Header {
        title,
        buttons: button.into_iter().collect(),
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};

    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{Opened, open};

    fn at_a_thread(
        cx: &mut TestAppContext,
        width: f32,
    ) -> Opened {
        let mut route = Route::default();
        route.enter_host("local");
        route.open_thread(("inv", "chat"));
        open(cx, (route, px(width)))
    }

    #[gpui::test]
    fn a_page_that_ios_ended_shows_its_thread_again(cx: &mut TestAppContext) {
        let mut opened = at_a_thread(cx, 402.0);
        let view = opened.web.shown().expect("the thread's page");
        let told = opened.web.told(view).len();
        opened.web.end();
        opened.settle();
        let rested = opened.rested();
        opened.settle();
        assert_eq!(opened.rested(), rested, "it is not at rest while it loads");
        opened.load();
        let again = opened.web.told(view).split_off(told).concat();
        assert!(again.contains("chat"), "{again}");
        opened.frame();
        assert_eq!(opened.rested(), rested + 1);
    }

    #[gpui::test]
    fn a_thread_that_is_gone_leaves_an_empty_page(cx: &mut TestAppContext) {
        let mut opened = at_a_thread(cx, 834.0);
        opened.web.gone.borrow_mut().push("chat".to_owned());
        opened.remove("chat");
        opened.settle();
        assert_eq!(opened.web.shown(), None);
        assert!(opened.window.debug_bounds("title-thread").is_none());
        assert_eq!(opened.web.live(), 1, "only the page that is kept ready");
    }
}
