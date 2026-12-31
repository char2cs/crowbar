use gpui::{
    AnyElement, InteractiveElement, IntoElement, ParentElement, StatefulInteractiveElement, Styled,
    div,
};
use sidebar::Intent;
use ui::{Icon, IconName, Skeleton};

use crate::look::Look;
use crate::look::face::{GLYPH, NAME, NAME_LINE};
use crate::look::sight::Sight;
use crate::look::thing::Thing;
use crate::view::draw::rowset::{Rowset, tell};
use crate::view::draw::{heading, words};

const BIG: f32 = 40.0;
const BIG_LINE: f32 = 44.0;
const ROUTE: f32 = 12.5;
const ROUTE_LINE: f32 = 18.0;
const NOTE: f32 = 15.0;
const NOTE_LINE: f32 = 20.0;
const SIDE: f32 = 18.0;
const TOP: f32 = 4.0;
const NOTE_TOP: f32 = 8.0;
const CORNER: f32 = 15.0;
const ROW: f32 = 50.0;
const BAR: (f32, f32) = (180.0, 14.0);

impl Rowset {
    pub(super) fn title(
        &self,
        name: &str,
        route: &str,
    ) -> AnyElement {
        let look = &self.look;
        let title = div()
            .relative()
            .mx(look.points(SIDE))
            .pt(look.points(TOP))
            .child(
                div()
                    .truncate()
                    .font_family(look.heading)
                    .text_size(Look::size(BIG))
                    .line_height(look.points(BIG_LINE))
                    .child(name.to_owned()),
            )
            .child(
                div()
                    .truncate()
                    .text_color(look.quiet())
                    .text_size(Look::size(ROUTE))
                    .line_height(look.points(ROUTE_LINE))
                    .child(route.to_owned()),
            );
        let sight = heading(name, "title".to_owned()).valued(Some(route.to_owned()));
        self.sights.note(title, sight).into_any_element()
    }

    pub(super) fn note(
        &self,
        at: usize,
        text: &str,
    ) -> AnyElement {
        let look = &self.look;
        let note = div()
            .relative()
            .mx(look.points(SIDE))
            .pt(look.points(NOTE_TOP))
            .text_color(look.quiet())
            .text_size(Look::size(NOTE))
            .line_height(look.points(NOTE_LINE))
            .child(text.to_owned());
        let sight = words(text, format!("note {at}"));
        self.sights.note(note, sight).into_any_element()
    }

    pub(super) fn press(
        &self,
        at: usize,
        label: &str,
        intent: &Intent,
    ) -> AnyElement {
        let look = &self.look;
        let icon = match intent {
            Intent::StartCreateSpace => IconName::Plus,
            _ => IconName::ArrowClockwise,
        };
        let id = format!("press {label}");
        let (view, intent) = (self.view.clone(), intent.clone());
        let pressed = look.pressed();
        let row = div()
            .id(("press", at))
            .relative()
            .mx(look.points(NOTE_TOP))
            .h(look.points(ROW))
            .px(look.points(TOP + NOTE_TOP))
            .gap(look.points(TOP + NOTE_TOP))
            .flex()
            .items_center()
            .rounded(look.points(CORNER))
            .active(move |style| style.bg(pressed))
            .on_click(move |_, _, cx| tell(&view, cx, |view, cx| view.perform(intent.clone(), cx)))
            .child(Icon::new(icon).size(look.points(GLYPH)).color(look.ink()))
            .child(
                div()
                    .text_size(Look::size(NAME))
                    .line_height(look.points(NAME_LINE))
                    .child(label.to_owned()),
            );
        let sight = Sight::button(label, Thing::Other(id));
        self.sights.note(row, sight).into_any_element()
    }

    pub(super) fn loading(
        &self,
        at: usize,
    ) -> AnyElement {
        let look = &self.look;
        let (width, height) = BAR;
        let bar = Skeleton::new(("loading", at), look.points(width), look.points(height));
        div()
            .h(look.points(ROW))
            .mx(look.points(SIDE))
            .flex()
            .items_center()
            .child(bar)
            .into_any_element()
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use sidebar::ScopeSync;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_page_begins_with_its_name_and_where_it_is(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        screen.press("row home crowbar");
        screen.press("row home later");
        let title = screen.element("title");
        assert_eq!(title.label, "Later");
        assert_eq!(title.value.as_deref(), Some("home/crowbar/main"));
        assert!(title.frame.top() < screen.element("row home dark").frame.top());
    }

    #[gpui::test]
    fn bars_stand_where_rows_will_be_and_are_not_read_out(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        screen.shell.reads(ScopeSync::Pending, &[]);
        screen.refresh();
        let ids: Vec<String> = screen
            .elements()
            .into_iter()
            .map(|one| one.id.into())
            .collect();
        assert_eq!(ids, ["hosts", "space home"]);
    }
}
