use gpui::{
    AnyElement, App, Context, Div, IntoElement as _, ParentElement as _, Pixels, Stateful,
    StatefulInteractiveElement as _, Styled as _, Window, div, px,
};
use stage::Page;
use ui::{IconName, Theme};

use crate::page::drawing::icon_button::icon_button;
use crate::page::drawing::words::words;
use crate::page::header::Header;
use crate::page::header::header_button::HeaderButton;
use crate::page::header::title::Title;
use crate::stage_view::StageView;
use crate::stage_view::stage_event::StageEvent;

const HEIGHT: f32 = 56.0;
const EDGE: f32 = 12.0;
const EDGE_WITHOUT_BUTTON: f32 = 20.0;
const GAP: f32 = 10.0;

impl StageView {
    pub(crate) fn bar(
        &self,
        (page, header): (Page, Option<&Header>),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Option<Div> {
        let leading = self.leading(page, window, cx);
        if leading.is_none() && header.is_none() {
            return None;
        }
        let edge = leading.as_ref().map_or(EDGE_WITHOUT_BUTTON, |_| EDGE);
        let title = header.map(|header| title((page, &header.title), window, cx));
        let buttons = header.into_iter().flat_map(|header| &header.buttons);
        let buttons: Vec<_> = buttons
            .map(|button| trailing((page, button), window, cx))
            .collect();
        let bar = div()
            .flex()
            .flex_none()
            .items_center()
            .gap(px(GAP))
            .h(height(window, cx))
            .pl(px(edge))
            .pr(px(EDGE))
            .children(leading)
            .child(div().flex_1().min_w_0().children(title))
            .children(buttons);
        Some(bar)
    }

    fn leading(
        &self,
        page: Page,
        window: &Window,
        cx: &Context<'_, Self>,
    ) -> Option<AnyElement> {
        if !self.stage().shows_back(page) {
            return None;
        }
        let button = button("back", IconName::CaretLeft, "Back");
        let back = cx.listener(|this, _, window, cx| this.go_back(window, cx));
        let button = icon_button(page, &button, window, cx);
        Some(button.on_click(back).into_any_element())
    }
}

fn button(
    id: &'static str,
    icon: IconName,
    label: &'static str,
) -> HeaderButton {
    HeaderButton {
        id,
        icon,
        label: label.into(),
    }
}

fn trailing(
    (page, button): (Page, &HeaderButton),
    window: &Window,
    cx: &Context<'_, StageView>,
) -> Stateful<Div> {
    let id = button.id;
    let press = cx.listener(move |_, _, _, cx| cx.emit(StageEvent::Button(page, id)));
    icon_button(page, button, window, cx).on_click(press)
}

fn height(
    window: &Window,
    cx: &App,
) -> Pixels {
    px(HEIGHT * Theme::of(window, cx).ui_scale().max(1.0))
}

fn title(
    (page, title): (Page, &Title),
    window: &Window,
    cx: &Context<'_, StageView>,
) -> AnyElement {
    match title {
        Title::Blank => div().into_any_element(),
        Title::View(view) => view.clone().into_any_element(),
        Title::Words(said) => {
            let height = height(window, cx);
            words((page, said, height), window, cx).into_any_element()
        },
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};

    use super::*;
    use crate::page::body::Body;
    use crate::page::filling::Filling;
    use crate::page::header::words::Words;
    use crate::test_support::opened::open;

    fn with_a_button() -> Filling {
        let title = Title::Words(Words {
            name: "main".into(),
            opens: Some("review changes".into()),
            ..Words::default()
        });
        let header = Header {
            title,
            buttons: vec![button("files", IconName::Folder, "Files")],
        };
        Filling {
            header: Some(header),
            body: Body::Empty,
        }
    }

    #[gpui::test]
    fn the_title_and_the_buttons_tell_the_owner_of_the_page(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Code, px(402.0)));
        opened.change(|view, _, cx| view.fill(Page::Code, with_a_button(), cx));
        opened.press("title-code");
        opened.press("files-code");
        let want = [
            StageEvent::Title(Page::Code),
            StageEvent::Button(Page::Code, "files"),
        ];
        assert_eq!(opened.heard(), want);
        let bounds = ["back-code", "title-code", "files-code"].map(|part| opened.bounds(part));
        let is_apart = bounds.windows(2).all(|two| two[0].right() <= two[1].left());
        assert!(is_apart, "{bounds:?}");
        assert_eq!(bounds[2].right(), px(402.0 - EDGE));
    }

    #[gpui::test]
    fn an_empty_page_has_its_way_back_and_nothing_else(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Code, px(402.0)));
        opened.change(|view, _, cx| view.fill(Page::Code, Filling::default(), cx));
        assert!(opened.window.debug_bounds("title-code").is_none());
        opened.press("back-code");
        assert_eq!(opened.stage().opened(), Page::Thread);
    }

    #[gpui::test]
    fn beside_the_list_a_page_needs_no_way_back(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Thread, px(834.0)));
        assert!(opened.window.debug_bounds("back-thread").is_none());
        let title = opened.bounds("title-thread").left();
        let page = opened.bounds("page-thread").left();
        assert_eq!(title - page, px(EDGE_WITHOUT_BUTTON));
    }
}
