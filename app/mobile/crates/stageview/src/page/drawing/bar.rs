use gpui::{
    AnyElement, App, Context, Div, InteractiveElement as _, IntoElement as _, ParentElement as _,
    Pixels, Styled as _, Window, div, px,
};
use sheet::Face;
use stage::Page;
use ui::{ReadPart, Readable as _, Theme};

use crate::glass::header_place::{EDGE, GAP, HeaderPlace, SIDE};
use crate::page::drawing::words::words;
use crate::page::header::Header;
use crate::page::header::title::Title;
use crate::stage_view::StageView;
use crate::stage_view::draw::seen::Seen;

const HEIGHT: f32 = 56.0;
const EDGE_WITHOUT_BUTTON: f32 = 20.0;
const HALF: f32 = 0.5;

impl StageView {
    pub(crate) fn bar(
        &self,
        (seen, header): (Seen, Option<&Header>),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Option<Div> {
        let (page, sides) = (seen.page, seen.sides);
        let leading = self.leading(page);
        if leading.is_none() && header.is_none() {
            return None;
        }
        let edge = leading.as_ref().map_or(EDGE_WITHOUT_BUTTON, |_| EDGE);
        let title = header.map(|header| title((page, &header.title), window, cx));
        let words = div()
            .flex_1()
            .min_w_0()
            .opacity(self.share_of_the_words(page, window, cx));
        let place = HeaderPlace {
            column: None,
            left: seen.x,
            right: seen.x + seen.width,
            middle: middle_of_the_bar(window, cx),
            sides,
        };
        let aside = place.past_the_margin();
        let trailing = self.trailing(page).into_iter();
        let bar = div()
            .flex()
            .flex_none()
            .items_center()
            .gap(px(GAP))
            .h(height(window, cx))
            .pl(px(sides.left + edge))
            .pr(px(sides.right + EDGE))
            .children(leading.map(|face| room(face, 0.0)))
            .child(words.children(title))
            .children(trailing.map(|face| room(face, aside)));
        Some(bar)
    }

    pub(crate) fn share_of_the_words(
        &self,
        page: Page,
        window: &Window,
        cx: &App,
    ) -> f32 {
        let share = self.stage().share_of(page, self.moment(window, cx));
        ((share - HALF) / (1.0 - HALF)).max(0.0)
    }
}

pub(crate) fn middle_of_the_bar(
    window: &Window,
    cx: &App,
) -> f32 {
    f32::from(height(window, cx)) / 2.0
}

pub(crate) fn end_of_the_bar(
    window: &Window,
    cx: &App,
) -> f32 {
    f32::from(height(window, cx)) - (HEIGHT - SIDE) * HALF
}

fn room(
    face: Face,
    aside: f32,
) -> Div {
    let selector = face.id.clone();
    div()
        .debug_selector(move || selector)
        .relative()
        .left(px(aside))
        .flex_none()
        .size(px(SIDE))
        .readable(ReadPart::button(face.id, face.label))
}

pub(crate) fn height(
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
    use gpui::{AppContext as _, IntoElement, Render, TestAppContext, px};
    use stage::{Gesture, Layer};
    use ui::IconName;

    use super::*;
    use crate::page::body::Body;
    use crate::page::filling::Filling;
    use crate::page::header::words::Words;
    use crate::stage_view::stage_event::StageEvent;
    use crate::test_support::list::List;
    use crate::test_support::opened::{Opened, between, open, open_between};

    fn with_a_button() -> Filling {
        let title = Title::Words(Words {
            name: "a long name of a thread that needs two lines".into(),
            opens: Some("review changes".into()),
            ..Words::default()
        });
        let header = Header {
            title,
            buttons: vec![
                Face::new(("save", "Save"), IconName::FloppyDisk),
                Face::new(("files", "Files"), IconName::Folder),
            ],
        };
        Filling {
            header: Some(header),
            body: Body::Empty,
            ..Filling::default()
        }
    }

    fn stand_in_their_rooms(opened: &mut Opened) {
        for (button, room) in
            opened
                .glass()
                .into_iter()
                .zip(["save-code", "back-code", "files-code"])
        {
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
        let bounds =
            ["back-code", "title-code", "save-code", "files-code"].map(|part| opened.bounds(part));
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
    fn a_header_stands_between_the_sides(cx: &mut TestAppContext) {
        for (width, left, right) in [(466.0, 0.0, 84.0), (874.0, 59.0, 59.0)] {
            let mut opened = open_between(cx, (Page::Code, px(width)), between(left, right));
            opened.change(|view, _, cx| view.fill(Page::Code, with_a_button(), cx));
            stand_in_their_rooms(&mut opened);
            let title = opened.bounds("title-code");
            assert!(title.left() >= px(left), "{title:?}");
            assert!(title.right() <= px(width - right), "{title:?}");
        }
    }

    #[gpui::test]
    fn the_button_in_the_strip_beside_the_files_has_its_room_there(cx: &mut TestAppContext) {
        for (width, right) in [(402.0, 0.0), (466.0, 84.0)] {
            let mut opened = open_between(cx, (Page::Files, px(width)), between(0.0, right));
            opened.change(|view, _, cx| view.fill(Page::Code, with_a_button(), cx));
            let frame = opened.glass().pop().expect("the button in the strip").frame;
            let room = opened.bounds("files-code");
            let apart = [
                frame.x - f32::from(room.left()),
                frame.width - f32::from(room.size.width),
            ];
            assert!(apart.iter().all(|by| by.abs() < 0.5), "{width}: {apart:?}");
        }
    }

    #[gpui::test]
    fn the_words_leave_before_those_of_the_next_page_come(cx: &mut TestAppContext) {
        type Case = (Page, Gesture, f32, [f32; 2]);
        const DEEPER: Gesture = Gesture::Deeper(Layer::Pages);
        const BACK: Gesture = Gesture::Back(Layer::Pages);
        const CASES: [Case; 7] = [
            (Page::Threads, DEEPER, 0.0, [1.0, 0.0]),
            (Page::Threads, DEEPER, -0.25, [0.5, 0.0]),
            (Page::Threads, DEEPER, -0.5, [0.0, 0.0]),
            (Page::Threads, DEEPER, -0.75, [0.0, 0.5]),
            (Page::Thread, BACK, 0.25, [0.0, 0.5]),
            (Page::Thread, BACK, 0.75, [0.5, 0.0]),
            (Page::Thread, BACK, 0.0, [0.0, 1.0]),
        ];
        let widths = [(402.0, false), (1210.0, true)];
        let all = CASES
            .iter()
            .flat_map(|case| widths.map(|width| (case, width)));
        for ((page, gesture, travelled, want), (width, is_wide)) in all {
            let mut opened = open(cx, (*page, px(width)));
            with_a_red_title(&mut opened);
            opened.change(|view, window, cx| view.begin(*gesture, window, cx));
            opened.change(|view, window, cx| view.follow(travelled * width, window, cx));
            let always = is_wide.then_some([1.0; 2]);
            let want = always.unwrap_or(*want);
            assert_eq!(shares(&mut opened), want, "{page:?} {travelled} {width}");
            assert_eq!(
                [ink(&mut opened)],
                want[1..],
                "{page:?} {travelled} {width}"
            );
        }
    }

    #[gpui::test]
    fn a_list_hears_how_much_of_its_words_is_seen(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Threads, px(402.0)));
        let list = opened.window.update(|_, cx| List::new(cx));
        opened.change(|view, _, cx| view.fill(Page::Threads, list.filling(), cx));
        let deeper = Gesture::Deeper(Layer::Pages);
        opened.change(|view, window, cx| view.begin(deeper, window, cx));
        for (travelled, want) in [(0.0, 1.0), (-100.5, 0.5), (-250.0, 0.0)] {
            opened.change(|view, window, cx| view.follow(travelled, window, cx));
            let told = opened.window.update(|_, cx| list.drawn(cx).words);
            assert!((told - want).abs() < 0.01, "{travelled}: {told}");
        }
    }

    struct Red;

    impl Render for Red {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            div().h(px(HEIGHT)).bg(gpui::red())
        }
    }

    fn with_a_red_title(opened: &mut Opened) {
        let red = opened.window.update(|_, cx| cx.new(|_| Red));
        let header = Header {
            title: Title::View(red.into()),
            buttons: Vec::new(),
        };
        let filling = Filling {
            header: Some(header),
            body: Body::Empty,
            ..Filling::default()
        };
        opened.change(|view, _, cx| view.fill(Page::Thread, filling, cx));
    }

    fn ink(opened: &mut Opened) -> f32 {
        let quads = opened.window.update(|window, _| window.painted_quads());
        let solid = quads.iter().filter_map(|quad| quad.background.as_solid());
        let red = solid.filter(|fill| gpui::red().opacity(fill.a) == *fill);
        (red.map(|fill| fill.a).fold(0.0, f32::max) * 100.0).round() / 100.0
    }

    fn shares(opened: &mut Opened) -> [f32; 2] {
        let view = opened.view.clone();
        opened.window.update(|window, cx| {
            let view = view.read(cx);
            let share = |page| view.share_of_the_words(page, window, cx);
            [Page::Threads, Page::Thread].map(|page| (share(page) * 100.0).round() / 100.0)
        })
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

    #[gpui::test]
    fn the_button_of_the_threads_stands_amid_their_grown_header(cx: &mut TestAppContext) {
        for (scale, middle) in [(1.0, 28.0), (3.0, 84.0)] {
            let mut opened = open(cx, (Page::Threads, px(402.0)));
            opened
                .window
                .update(|_, cx| Theme::app(cx).with_text_scale(scale).install(cx));
            opened.draw();
            let view = opened.view.clone();
            let found = opened
                .window
                .update(|window, cx| view.update(cx, |_, cx| middle_of_the_bar(window, cx)));
            assert!((found - middle).abs() < 0.01, "{scale}: {found}");
        }
    }
}
