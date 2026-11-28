use gpui::prelude::FluentBuilder as _;
use gpui::{
    AnyElement, Context, Div, FontWeight, InteractiveElement, IntoElement, MouseButton,
    ParentElement, StatefulInteractiveElement, Styled, div, px, relative,
};
use sidebar::{Mark, Project};
use ui::{Palette, Surface, Theme};

use crate::column::mark_view::{SPACE_TILE, mark_view};
use crate::sidebar::Sidebar;

const HEIGHT: f32 = 32.0;
const PADDING: f32 = 8.0;
const RADIUS: f32 = 9.0;
const GAP: f32 = 8.0;
const NAME_SIZE: f32 = 13.0;
const NAME_LINE: f32 = 18.0;
const NAME_MAX: f32 = 130.0;
const UNNAMED: &str = "No space";

impl Sidebar {
    pub(super) fn current_space(&self) -> Option<Project> {
        let active = self.data.active_project();
        self.data
            .projects()
            .into_iter()
            .find(|project| Some(&project.id) == active.as_ref())
    }

    pub(super) fn space_button(
        &self,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let palette = &Theme::of(cx).palette(Surface::Chrome);
        let current = self.current_space();
        let (mut share, mut leaving) = (0.0, None);
        for (id, place) in self.shown_spaces(cx) {
            match current.as_ref().filter(|space| space.id == id) {
                Some(_) => share = place,
                None => leaving = Some((id, place)),
            }
        }
        let leaving = leaving.and_then(|(id, place)| {
            let space = self
                .data
                .projects()
                .into_iter()
                .find(|space| space.id == id)?;
            let face = face(Some(space), palette);
            Some(face.absolute().top_0().left(relative(place)).w_full())
        });
        let soft = palette.sidebar_element_hover();
        div()
            .id("space-button")
            .debug_selector(|| "space-button".into())
            .relative()
            .flex()
            .min_w_0()
            .h(px(HEIGHT))
            .overflow_hidden()
            .rounded(px(RADIUS))
            .cursor_pointer()
            .hover(move |style| style.bg(soft))
            .when(self.space_list.is_some(), move |button| button.bg(soft))
            .on_mouse_down(MouseButton::Left, |_, _, cx| cx.stop_propagation())
            .on_click(cx.listener(|this, _, window, cx| this.toggle_space_list(window, cx)))
            .child(face(current, palette).relative().left(relative(share)))
            .children(leaving)
            .into_any_element()
    }
}

fn face(
    space: Option<Project>,
    palette: &Palette,
) -> Div {
    let selector = space.as_ref().map_or_else(String::new, |space| {
        format!("space-face-{}", space.id.as_str())
    });
    let (mark, name) = space.map_or_else(
        || (Mark::Fallback, UNNAMED.to_owned()),
        |space| (space.mark, space.name),
    );
    let name = div()
        .min_w_0()
        .max_w(px(NAME_MAX))
        .truncate()
        .text_size(px(NAME_SIZE))
        .line_height(px(NAME_LINE))
        .font_weight(FontWeight::SEMIBOLD)
        .child(name);
    div()
        .debug_selector(move || selector)
        .flex()
        .min_w_0()
        .items_center()
        .gap(px(GAP))
        .h(px(HEIGHT))
        .px(px(PADDING))
        .child(mark_view(&mark, px(SPACE_TILE), palette))
        .child(name)
}

#[cfg(test)]
mod tests {
    use crate::test_support::prelude::*;

    #[gpui::test]
    fn the_button_is_32px_high_and_no_wider_than_its_name_needs(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::rich());
        let button = cx.debug_bounds("space-button").expect("the button");
        assert_eq!(button.size.height, px(32.0));
        assert!(button.size.width < px(100.0), "{button:?}");
    }

    #[gpui::test]
    fn a_host_with_no_space_still_has_the_button(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::empty());
        assert_eq!(sidebar.read_with(cx, |this, _| this.current_space()), None);
        assert!(cx.debug_bounds("space-button").is_some());
    }
}
