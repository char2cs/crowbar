use gpui::{
    AnyElement, App, Context, Div, InteractiveElement as _, IntoElement as _, ParentElement as _,
    Pixels, Styled as _, Window, div, px,
};
use sheet::Face;
use stage::Page;
use ui::{ReadPart, Readable as _, Theme};

use crate::glass::header_place::{EDGE, SIDE};
use crate::page::drawing::words::words;
use crate::page::header::Header;
use crate::page::header::title::Title;
use crate::stage_view::StageView;

const HEIGHT: f32 = 56.0;
const EDGE_WITHOUT_BUTTON: f32 = 20.0;
const GAP: f32 = 10.0;

impl StageView {
    pub(crate) fn bar(
        &self,
        (page, header): (Page, Option<&Header>),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Option<Div> {
        let leading = self.leading(page);
        if leading.is_none() && header.is_none() {
            return None;
        }
        let edge = leading.as_ref().map_or(EDGE_WITHOUT_BUTTON, |_| EDGE);
        let title = header.map(|header| title((page, &header.title), window, cx));
        let bar = div()
            .flex()
            .flex_none()
            .items_center()
            .gap(px(GAP))
            .h(height(window, cx))
            .pl(px(edge))
            .pr(px(EDGE))
            .children(leading.map(room))
            .child(div().flex_1().min_w_0().children(title))
            .children(self.trailing(page).map(room));
        Some(bar)
    }
}

pub(crate) fn middle_of_the_bar(
    page: Page,
    window: &Window,
    cx: &App,
) -> f32 {
    let height = match page {
        Page::Threads => HEIGHT,
        _ => height(window, cx).into(),
    };
    height / 2.0
}

fn room(face: Face) -> Div {
    let selector = face.id.clone();
    div()
        .debug_selector(move || selector)
        .relative()
        .flex_none()
        .size(px(SIDE))
        .readable(ReadPart::button(face.id, face.label))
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
    use crate::stage_view::stage_event::StageEvent;
    use crate::test_support::opened::{Opened, open};

    fn with_a_button() -> Filling {
        let title = Title::Words(Words {
            name: "main".into(),
            opens: Some("review changes".into()),
            ..Words::default()
        });
        let header = Header {
            title,
            button: Some(Face::new(("files", "Files"), "Folder")),
        };
        Filling {
            header: Some(header),
            body: Body::Empty,
        }
    }

    fn stand_in_their_rooms(opened: &mut Opened) {
        for (button, room) in opened.glass().into_iter().zip(["back-code", "files-code"]) {
            let room = opened.bounds(room);
            let (frame, corner) = (button.frame, room.origin);
            let apart = [frame.x - f32::from(corner.x), frame.y - f32::from(corner.y)];
            assert!(apart.iter().all(|by| by.abs() < 0.5), "{apart:?}");
            assert_eq!([frame.width, frame.height], [44.0; 2]);
            assert_eq!([room.size.width, room.size.height], [px(44.0); 2]);
        }
    }

    #[gpui::test]
    fn the_title_leaves_the_buttons_their_room(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Code, px(402.0)));
        opened.change(|view, _, cx| view.fill(Page::Code, with_a_button(), cx));
        opened.press("title-code");
        assert_eq!(opened.heard(), [StageEvent::Title(Page::Code)]);
        let bounds = ["back-code", "title-code", "files-code"].map(|part| opened.bounds(part));
        let is_apart = bounds.windows(2).all(|two| two[0].right() <= two[1].left());
        assert!(is_apart, "{bounds:?}");
        for size in [15.0, 20.0] {
            let scaled = |cx: &mut App| Theme::app(cx).with_ui_font_size(size).install(cx);
            opened.window.update(|_, cx| scaled(cx));
            opened.draw();
            stand_in_their_rooms(&mut opened);
        }
    }

    #[gpui::test]
    fn an_empty_page_has_its_way_back_and_nothing_else(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Code, px(402.0)));
        opened.change(|view, _, cx| view.fill(Page::Code, Filling::default(), cx));
        assert!(opened.window.debug_bounds("title-code").is_none());
        let shown = opened.glass().into_iter().map(|button| button.face.id);
        assert_eq!(shown.collect::<Vec<_>>(), ["back-code"]);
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
