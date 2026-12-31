pub(crate) mod column;
mod escape;
pub(crate) mod header_place;
mod merged;
mod message_room;
mod press;

use gpui::{App, Window};
use sheet::{ElementState, Face, GlassButton};
use stage::{LevelPlace, Page, PagePlace, Scene};
use ui::IconName;

use crate::glass::header_place::HeaderPlace;
use crate::glass::merged::merged;
use crate::page::body::Body;
use crate::page::drawing::bar::middle_of_the_bar;
use crate::page::filling::Filling;
use crate::page::part::part;
use crate::stage_view::StageView;

const BACK: (&str, &str) = ("back", "Back");

impl StageView {
    #[must_use]
    pub fn header_buttons(
        &self,
        window: &Window,
        cx: &App,
    ) -> Vec<GlassButton> {
        if let Some(cover) = self.shown_cover() {
            return merged(cover.buttons(window, cx));
        }
        let scene = self.scene(window, cx);
        let pages = scene.visible();
        let buttons = pages.flat_map(|page| self.buttons_of((page, &scene), window, cx));
        merged(buttons.collect())
    }

    pub(crate) fn leading(
        &self,
        page: Page,
    ) -> Option<Face> {
        let (name, label) = BACK;
        let is_a_drawer = page == Page::Files && self.stage().shows_one_page();
        let shown = self.stage().shows_back(page) && !is_a_drawer;
        shown.then(|| Face::new((&part(name, page), label), IconName::CaretLeft))
    }

    pub(crate) fn trailing(
        &self,
        page: Page,
    ) -> Vec<Face> {
        let are_files_open = self.stage().opened() == Page::Files;
        let chosen = are_files_open.then_some(ElementState::Selected);
        let header = self.filling_of(page).and_then(|it| it.header.as_ref());
        let buttons = header.map_or_default(|header| header.buttons.clone());
        let named = buttons.into_iter().map(|button| {
            let id = part(&button.id, page).to_string();
            Face { id, ..button }
        });
        let mut named: Vec<_> = named.collect();
        let outermost = named.pop();
        let chosen = chosen.filter(|_| page == Page::Code);
        named.extend(outermost.map(|button| button.in_state(chosen)));
        named
    }

    pub(crate) fn filling_of(
        &self,
        page: Page,
    ) -> Option<&Filling> {
        self.slots().get(&page).map(|slot| &slot.filling)
    }

    fn buttons_of(
        &self,
        (page, scene): (&PagePlace, &Scene),
        window: &Window,
        cx: &App,
    ) -> Vec<GlassButton> {
        let share = self.stage().share_of(page.page, self.moment(window, cx));
        let place = self.header_place((page, scene), window, cx);
        let levels = match self.filling_of(page.page).map(|filling| &filling.body) {
            Some(Body::Levels(levels)) => shares(&scene.levels, page.x)
                .into_iter()
                .map(|(level, share)| levels.leading(level, cx).seen_by(share))
                .collect(),
            _ => Vec::new(),
        };
        let leading = levels.into_iter().chain(self.leading(page.page));
        let leading = leading.map(|face| place.leading(face.seen_by(share)));
        let trailing = self.trailing(page.page).into_iter().rev().enumerate();
        let trailing = trailing.map(|(nth, face)| place.trailing((nth, face.seen_by(share))));
        let is_free = |button: &GlassButton| {
            is_on_screen(button) && (place.column.is_none() || is_seen(button, page, scene))
        };
        leading.chain(trailing).filter(is_free).collect()
    }

    fn header_place(
        &self,
        (page, scene): (&PagePlace, &Scene),
        window: &Window,
        cx: &App,
    ) -> HeaderPlace {
        let middle = f32::from(self.top(window)) + middle_of_the_bar(page.page, window, cx);
        let is_alone = self.stage().shows_one_page();
        let screen = scene.shift + f32::from(window.viewport_size().width);
        let is_the_code = page.page == Page::Code;
        let aside = is_the_code.then_some(page.x - scene.push);
        let aside = aside.map_or(0.0, |by| by.min(0.0));
        let alone = is_alone.then_some(screen - page.width + aside);
        let left = alone.unwrap_or(page.x);
        HeaderPlace {
            column: (!is_alone).then_some(page.page),
            left,
            right: left + page.width,
            middle,
            sides: page.sides,
        }
    }
}

fn is_on_screen(button: &GlassButton) -> bool {
    button.frame.x + button.frame.width > 0.0
}

fn is_seen(
    button: &GlassButton,
    page: &PagePlace,
    scene: &Scene,
) -> bool {
    let (from, to) = (button.frame.x, button.frame.x + button.frame.width);
    let is_on_the_hosts = scene.push > 0.0 && from < scene.push;
    let above = scene.visible().skip_while(|other| other.page != page.page);
    let is_beneath = above
        .skip(1)
        .any(|other| other.x < to && other.x + other.width > from);
    !is_on_the_hosts && !is_beneath
}

fn shares(
    levels: &[LevelPlace],
    left: f32,
) -> Vec<(u16, f32)> {
    let [below, above] = levels else {
        return levels.iter().map(|place| (place.level, 1.0)).collect();
    };
    let share = (1.0 - (above.x - left) / above.width).clamp(0.0, 1.0);
    vec![(below.level, 1.0 - share), (above.level, share)]
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;
    use std::time::Duration;

    use gpui::{AnyView, AppContext as _, TestAppContext, px};
    use sheet::Frame;
    use stage::{Gesture, Layer};

    use super::*;
    use crate::page::header::Header;
    use crate::page::header::title::Title;
    use crate::stage_view::draw::cover::Cover;
    use crate::test_support::list::List;
    use crate::test_support::named::named;
    use crate::test_support::opened::{Opened, between, open, open_between};
    use crate::test_support::web::web;
    use crate::web::web_page::WebPage;

    const FILES: IconName = IconName::SidebarToggleRight;
    const PHONE: f32 = 402.0;
    const PAD: f32 = 1210.0;
    const DEEPER: Gesture = Gesture::Deeper(Layer::Pages);

    fn furnished(
        cx: &mut TestAppContext,
        (page, width): (Page, f32),
    ) -> Opened {
        let mut opened = open(cx, (page, px(width)));
        furnish(&mut opened);
        opened
    }

    fn furnish(opened: &mut Opened) {
        let list = opened.window.update(|_, cx| List::new(cx));
        opened.change(|view, _, cx| {
            view.fill(Page::Threads, list.filling(), cx);
            view.fill(Page::Thread, with_a_button("code", IconName::Code), cx);
            view.fill(Page::Code, with_a_button("files", FILES), cx);
        });
    }

    fn with_a_button(
        id: &str,
        icon: IconName,
    ) -> Filling {
        let header = Header {
            title: Title::Blank,
            buttons: vec![Face::new((id, id), icon)],
        };
        Filling {
            header: Some(header),
            body: Body::Empty,
            ..Filling::default()
        }
    }

    type Row = (String, f32);

    fn row(button: &GlassButton) -> Row {
        (button.face.id.clone(), button.frame.x.round())
    }

    fn shown(opened: &mut Opened) -> Vec<Row> {
        opened.glass().iter().map(row).collect()
    }

    type Margins<'a> = ((Page, f32), &'a [(&'a str, f32)]);
    const MARGINS: [Margins<'_>; 8] = [
        ((Page::Threads, PHONE), &[("way-0", 12.0)]),
        (
            (Page::Thread, PHONE),
            &[("back-thread", 12.0), ("code-thread", 346.0)],
        ),
        (
            (Page::Code, PHONE),
            &[("back-code", 12.0), ("files-code", 346.0)],
        ),
        ((Page::Files, PHONE), &[("files-code", 3.0)]),
        (
            (Page::Thread, PAD),
            &[("way-0", 12.0), ("code-thread", 1154.0)],
        ),
        (
            (Page::Code, PAD),
            &[
                ("way-0", 12.0),
                ("files-code", 1154.0),
                ("code-thread", 684.0),
            ],
        ),
        (
            (Page::Files, PAD),
            &[
                ("back-thread", 12.0),
                ("files-code", 744.0),
                ("code-thread", 324.0),
            ],
        ),
        (
            (Page::Code, 834.0),
            &[
                ("back-thread", 12.0),
                ("files-code", 778.0),
                ("code-thread", 324.0),
            ],
        ),
    ];

    #[gpui::test]
    fn each_page_has_its_buttons_at_the_outer_margins(cx: &mut TestAppContext) {
        for (place, want) in MARGINS {
            let mut opened = furnished(cx, place);
            let want: Vec<Row> = want.iter().map(|(id, x)| ((*id).to_owned(), *x)).collect();
            assert_eq!(shown(&mut opened), want, "{place:?}");
        }
    }

    #[gpui::test]
    fn the_buttons_and_their_rooms_stand_between_the_sides(cx: &mut TestAppContext) {
        type Case<'a> = ((f32, f32), f32, Page, &'a [(&'a str, f32)]);
        const CASES: [Case<'_>; 4] = [
            (
                (0.0, 84.0),
                466.0,
                Page::Thread,
                &[("back-thread", 12.0), ("code-thread", 326.0)],
            ),
            ((0.0, 84.0), 466.0, Page::Files, &[("files-code", 3.0)]),
            (
                (59.0, 59.0),
                874.0,
                Page::Thread,
                &[("way-0", 71.0), ("code-thread", 759.0)],
            ),
            (
                (59.0, 59.0),
                874.0,
                Page::Files,
                &[("back-code", 71.0), ("files-code", 423.0)],
            ),
        ];
        for ((left, right), width, page, want) in CASES {
            let mut opened = open_between(cx, (page, px(width)), between(left, right));
            furnish(&mut opened);
            let want: Vec<Row> = want.iter().map(|(id, x)| ((*id).to_owned(), *x)).collect();
            assert_eq!(shown(&mut opened), want, "{page:?} on {width}");
        }
    }

    #[gpui::test]
    fn the_glass_stays_while_one_page_slides_over_another(cx: &mut TestAppContext) {
        type Case<'a> = (f32, &'a str, &'a [(IconName, f32)]);
        const CASES: [Case<'_>; 3] = [
            (
                -0.25,
                "way-0",
                &[(IconName::SidebarToggle, 0.75), (IconName::CaretLeft, 0.25)],
            ),
            (
                -0.75,
                "back-thread",
                &[(IconName::SidebarToggle, 0.25), (IconName::CaretLeft, 0.75)],
            ),
            (0.0, "way-0", &[(IconName::SidebarToggle, 1.0)]),
        ];
        let mut opened = furnished(cx, (Page::Threads, PHONE));
        opened.change(|view, window, cx| view.begin(DEEPER, window, cx));
        for (share, id, marks) in CASES {
            opened.change(|view, window, cx| view.follow(share * PHONE, window, cx));
            let glass = opened.glass();
            let leading = &glass[0];
            assert_eq!(
                (leading.spot.as_str(), row(leading)),
                ("leading", (id.to_owned(), 12.0))
            );
            let found = leading.face.marks.iter();
            let found: Vec<_> = found
                .map(|mark| (mark.symbol.clone(), (mark.share * 100.0).round() / 100.0))
                .collect();
            assert_eq!(found, named(marks), "{share}");
            assert_eq!(
                glass.len() > 1,
                share < -0.5,
                "the way to the code at {share}"
            );
        }
    }

    #[gpui::test]
    fn the_files_push_the_code_aside_with_its_buttons(cx: &mut TestAppContext) {
        type Case<'a> = (f32, &'a [(&'a str, f32)]);
        const CASES: [Case<'_>; 4] = [
            (0.0, &[("back-code", 12.0), ("files-code", 346.0)]),
            (0.125, &[("back-code", -32.0), ("files-code", 302.0)]),
            (0.5, &[("files-code", 170.0)]),
            (1.0, &[("files-code", 3.0)]),
        ];
        let mut opened = furnished(cx, (Page::Code, PHONE));
        opened.change(|view, window, cx| view.begin(DEEPER, window, cx));
        for (share, want) in CASES {
            opened.change(|view, window, cx| view.follow(-share * 352.0, window, cx));
            let want: Vec<Row> = want.iter().map(|(id, x)| ((*id).to_owned(), *x)).collect();
            assert_eq!(shown(&mut opened), want, "{share}");
            let glass = opened.glass();
            let marks = glass.iter().map(|button| button.face.share());
            assert!(marks.min_by(f32::total_cmp) > Some(0.99), "{share}");
        }
    }

    #[gpui::test]
    fn a_folder_that_opens_turns_the_button_of_the_page_before(cx: &mut TestAppContext) {
        for width in [PHONE, PAD] {
            let mut opened = furnished(cx, (Page::Threads, width));
            opened.settle(|view, window, cx| view.open_level(1, window, cx));
            assert_eq!(row(&opened.glass()[0]), ("way-1".to_owned(), 12.0));
            let up = Gesture::Back(Layer::Path);
            opened.change(|view, window, cx| view.begin(up, window, cx));
            opened.change(|view, window, cx| view.follow(100.0, window, cx));
            let glass = opened.glass();
            assert_eq!(row(&glass[0]), ("way-1".to_owned(), 12.0), "{width}");
            let marks = &glass[0].face.marks;
            assert_eq!(marks.len(), 1, "the same symbol: {marks:?}");
        }
    }

    #[gpui::test]
    fn the_buttons_move_with_the_hosts(cx: &mut TestAppContext) {
        for (page, width) in [(Page::Threads, PHONE), (Page::Files, PAD)] {
            let mut opened = furnished(cx, (page, width));
            let before = shown(&mut opened);
            opened.settle(|view, window, cx| view.open_strip(window, cx));
            let moved: Vec<Row> = before.into_iter().map(|(id, x)| (id, x + 88.0)).collect();
            assert_eq!(shown(&mut opened), moved);
        }
    }

    #[gpui::test]
    fn a_column_that_leaves_takes_its_button_along(cx: &mut TestAppContext) {
        let mut opened = furnished(cx, (Page::Code, PAD));
        opened.change(|view, window, cx| view.open(Page::Files, window, cx));
        opened.wait(Duration::from_millis(90));
        let (page, glass) = (opened.bounds("page-thread").left(), opened.glass());
        let of_the_thread = glass.iter().find(|button| button.spot == "leading-thread");
        let of_the_thread = of_the_thread.expect("the way back").frame.x;
        assert!(page > px(12.0), "it is on its way: {page:?}");
        assert!((of_the_thread - f32::from(page) - 12.0).abs() < 1.0);
    }

    #[gpui::test]
    fn the_files_are_chosen_while_they_are_open(cx: &mut TestAppContext) {
        type Case<'a> = ((Page, f32), &'a str, &'a [ElementState]);
        const CASES: [Case<'_>; 4] = [
            ((Page::Code, PHONE), "files-code", &[]),
            (
                (Page::Files, PHONE),
                "files-code",
                &[ElementState::Selected],
            ),
            ((Page::Code, PAD), "files-code", &[]),
            ((Page::Files, PAD), "files-code", &[ElementState::Selected]),
        ];
        for (place, id, want) in CASES {
            let mut opened = furnished(cx, place);
            let glass = opened.glass();
            let found = glass.iter().find(|button| button.face.id == id);
            let states = found.map(|button| button.face.states.as_slice());
            assert_eq!(states, Some(want), "{place:?}");
        }
    }

    fn with_two_buttons() -> Filling {
        let mut filling = with_a_button("files", FILES);
        let header = filling.header.as_mut().expect("a header");
        let save = Face::new(("save", "Save"), IconName::FloppyDisk);
        header.buttons.insert(0, save);
        filling
    }

    #[gpui::test]
    fn a_second_button_stands_inside_the_first_and_is_never_chosen(cx: &mut TestAppContext) {
        type Case<'a> = ((Page, f32), &'a str, Option<(f32, bool)>);
        const CASES: [Case<'_>; 5] = [
            ((Page::Code, PHONE), "save-code", Some((292.0, false))),
            ((Page::Code, PHONE), "files-code", Some((346.0, false))),
            ((Page::Files, PHONE), "save-code", None),
            ((Page::Files, PAD), "save-code", Some((690.0, false))),
            ((Page::Files, PAD), "files-code", Some((744.0, true))),
        ];
        for (place, id, want) in CASES {
            let mut opened = furnished(cx, place);
            opened.change(|view, _, cx| view.fill(Page::Code, with_two_buttons(), cx));
            let glass = opened.glass();
            let found = glass.iter().find(|button| button.face.id == id);
            let found = found.map(|it| (it.frame.x.round(), !it.face.states.is_empty()));
            assert_eq!(found, want, "{id} at {place:?}");
        }
    }

    struct Over(AnyView, Cell<bool>);

    impl Cover for Over {
        fn view(&self) -> AnyView {
            self.0.clone()
        }

        fn lets_through(
            &self,
            _: &App,
        ) -> bool {
            true
        }

        fn buttons(
            &self,
            _: &Window,
            _: &App,
        ) -> Vec<GlassButton> {
            vec![GlassButton {
                spot: "over".to_owned(),
                frame: Frame::square((8.0, 8.0), 44.0),
                face: Face::new(("cancel", "Cancel"), IconName::X),
            }]
        }

        fn leave(
            &self,
            _: &mut App,
        ) {
            self.1.set(true);
        }
    }

    #[gpui::test]
    fn over_a_cover_only_its_own_button_shows(cx: &mut TestAppContext) {
        let mut opened = furnished(cx, (Page::Thread, PHONE));
        let blank = opened
            .window
            .update(|_, cx| cx.new(|_| WebPage::new(web())));
        let over = Rc::new(Over(blank.into(), Cell::new(false)));
        let cover = Rc::clone(&over);
        opened.change(|view, _, cx| view.cover(Some(cover), cx));
        assert_eq!(shown(&mut opened), [("cancel".to_owned(), 8.0)]);
        opened.press_glass("back-thread");
        assert!(!over.1.get() && opened.stage().opened() == Page::Thread);
        opened.press_glass("cancel");
        assert!(over.1.get());
    }
}
