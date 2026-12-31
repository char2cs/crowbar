use gpui::{Context, Window};
use stage::Page;

use crate::glass::{BACK, CLOSE_FILES};
use crate::page::body::Body;
use crate::page::part::part;
use crate::stage_view::StageView;
use crate::stage_view::stage_event::StageEvent;

impl StageView {
    pub fn press(
        &mut self,
        id: &str,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let shown = self.header_buttons(window, cx);
        if !shown.iter().any(|button| button.face.id == id) {
            return;
        }
        if let Some(cover) = self.shown_cover() {
            return cover.leave(cx);
        }
        if self.stage().shows_strip() {
            return self.shut_strip(window, cx);
        }
        self.press_on_a_page(id, window, cx);
    }

    fn press_on_a_page(
        &mut self,
        id: &str,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        if id == CLOSE_FILES.0 {
            return self.open(Page::Code, window, cx);
        }
        if Page::ALL.iter().any(|page| part(BACK.0, *page) == id) {
            return self.go_back(window, cx);
        }
        let named = Page::ALL.into_iter().find_map(|page| {
            let button = self.filling_of(page)?.header.as_ref()?.button.as_ref()?;
            (part(&button.id, page) == id).then(|| (page, button.id.clone()))
        });
        if let Some((page, button)) = named {
            return cx.emit(StageEvent::Button(page, button));
        }
        let threads = self.filling_of(Page::Threads).cloned();
        if let Some(Body::Levels(levels)) = threads.map(|filling| filling.body) {
            levels.press(id, cx);
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use sheet::Face;

    use super::*;
    use crate::page::filling::Filling;
    use crate::page::header::Header;
    use crate::page::header::title::Title;
    use crate::test_support::list::List;
    use crate::test_support::opened::open;

    const PHONE: f32 = 402.0;

    #[gpui::test]
    fn the_way_back_leads_one_page_back(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Files, px(PHONE)));
        for (button, now) in [
            ("close-files", Page::Code),
            ("back-code", Page::Thread),
            ("back-code", Page::Thread),
            ("back-thread", Page::Threads),
        ] {
            opened.press_glass(button);
            assert_eq!(opened.stage().opened(), now, "{button}");
        }
        assert_eq!(opened.heard().len(), 3);
    }

    #[gpui::test]
    fn the_owner_of_a_page_hears_of_its_button(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Code, px(PHONE)));
        let header = Header {
            title: Title::Blank,
            button: Some(Face::new(("files", "Files"), "Folder")),
        };
        let filling = Filling {
            header: Some(header),
            ..Filling::default()
        };
        opened.change(|view, _, cx| view.fill(Page::Code, filling, cx));
        opened.press_glass("files-code");
        assert_eq!(
            opened.heard(),
            [StageEvent::Button(Page::Code, "files".to_owned())]
        );
    }

    #[gpui::test]
    fn a_list_hears_of_its_button_and_the_hosts_close_first(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Threads, px(PHONE)));
        let list = opened.window.update(|_, cx| List::new(cx));
        opened.change(|view, _, cx| view.fill(Page::Threads, list.filling(), cx));
        opened.settle(|view, window, cx| view.open_strip(window, cx));
        for pressed in [&[][..], &["way-0".to_owned()]] {
            opened.press_glass("way-0");
            assert!(!opened.stage().shows_strip());
            let heard = opened.window.update(|_, cx| list.pressed(cx));
            assert_eq!(heard, pressed);
        }
    }
}
