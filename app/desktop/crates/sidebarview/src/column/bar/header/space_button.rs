use gpui::prelude::FluentBuilder as _;
use gpui::{
    AnyElement, Context, Div, FontWeight, InteractiveElement, IntoElement, MouseButton,
    ParentElement, StatefulInteractiveElement, Styled, Window, div, px,
};
use sidebar::{Mark, Project, ProjectId};
use ui::text_size;
use ui::{ClickTarget as _, Palette, Surface, Theme};

use crate::column::bar::header::sliding_faces::SlidingFaces;
use crate::column::mark::{SPACE_TILE, mark_view};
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
    pub(super) fn space_button(
        &self,
        spaces: &[Project],
        shown: Vec<(ProjectId, f32)>,
        (window, cx): (&Window, &mut Context<'_, Self>),
    ) -> AnyElement {
        let palette = &Theme::of(window, cx).palette(Surface::Chrome);
        let named = |id| spaces.iter().find(|space| space.id == id).cloned();
        let mut shown: Vec<(Option<Project>, f32)> = shown
            .into_iter()
            .map(|(id, share)| (named(id), share))
            .collect();
        if shown.is_empty() {
            shown.push((None, 0.0));
        }
        let faces = shown.into_iter().map(|(space, share)| {
            let face = face(space, palette).w_full().into_any_element();
            (face, share)
        });
        let soft = palette.sidebar_element_hover();
        div()
            .id("space-button")
            .debug_selector(|| "space-button".into())
            .relative()
            .flex()
            .flex_none()
            .max_w_full()
            .h(px(HEIGHT))
            .overflow_hidden()
            .rounded(px(RADIUS))
            .cursor_pointer()
            .hover(move |style| style.bg(soft))
            .when(self.is_overview_open(), move |button| button.bg(soft))
            .on_mouse_down(MouseButton::Left, |_, _, cx| cx.stop_propagation())
            .on_click(cx.listener(|this, _, window, cx| this.toggle_overview(window, cx)))
            .child(SlidingFaces::new(faces.collect(), px(HEIGHT)))
            .click_target()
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
        .text_size(text_size::of(NAME_SIZE))
        .line_height(text_size::of(NAME_LINE))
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
        let (_, _, cx) = open(cx, DemoShell::empty());
        assert!(cx.debug_bounds("space-face-inv").is_none(), "unnamed");
        assert!(cx.debug_bounds("space-button").is_some());
    }
}
