use gpui::{
    AnyElement, Context, Div, ElementId, InteractiveElement, IntoElement, MouseButton,
    ParentElement, SharedString, StatefulInteractiveElement, Styled, Window, div, px,
};
use sidebar::Project;
use ui::{HoverFill, Palette, Surface, Theme, Tooltip, radius};

use crate::column::mark_view::{SPACE_TILE, mark_view};
use crate::sidebar::Sidebar;

const SIZE: f32 = 26.0;
const MARGIN: f32 = 6.0;
const IDLE_ALPHA: f32 = 0.8;

impl Sidebar {
    pub(super) fn space_marks(
        &self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let palette = &Theme::of(cx).palette(Surface::Chrome);
        let active = self.data.active_project();
        let marks: Vec<AnyElement> = self
            .data
            .projects()
            .iter()
            .filter(|project| Some(&project.id) != active.as_ref())
            .map(|project| Self::space_mark(project, palette, (window, cx)))
            .collect();
        div()
            .flex()
            .flex_wrap()
            .min_w_0()
            .h(px(SIZE))
            .mx(px(MARGIN))
            .overflow_hidden()
            .on_mouse_down(MouseButton::Left, |_, _, cx| cx.stop_propagation())
            .children(marks)
    }

    fn space_mark(
        project: &Project,
        palette: &Palette,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) -> AnyElement {
        let group = SharedString::from(format!("space-quick-{}", project.id.as_str()));
        let fill = palette.sidebar_element_hover();
        let tile = HoverFill::new(ElementId::from(group.clone()), fill)
            .apply(mark_frame(project, &group, palette), (window, &mut **cx));
        let picked = project.id.clone();
        let button = tile.on_click(cx.listener(move |this, _, window, cx| {
            this.pick_space(picked.clone(), window, cx);
        }));
        let id = ElementId::from(SharedString::from(format!("tip-{group}")));
        Tooltip::new(id, project.name.clone(), button).into_any_element()
    }
}

fn mark_frame(
    project: &Project,
    group: &SharedString,
    palette: &Palette,
) -> Div {
    let tile = div()
        .opacity(IDLE_ALPHA)
        .group_hover(group.clone(), |style| style.opacity(1.0))
        .child(mark_view(&project.mark, px(SPACE_TILE), palette));
    let selector = group.clone();
    div()
        .debug_selector(move || selector.to_string())
        .group(group.clone())
        .flex()
        .flex_none()
        .items_center()
        .justify_center()
        .size(px(SIZE))
        .rounded(radius::MD)
        .cursor_pointer()
        .child(tile)
}

#[cfg(test)]
mod tests {
    use crate::test_support::prelude::*;

    #[gpui::test]
    fn only_whole_marks_show_when_the_header_runs_out_of_room(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::rich());
        let first = cx.debug_bounds("space-quick-website").expect("a mark");
        let second = cx.debug_bounds("space-quick-api").expect("a mark");
        assert_eq!(first.size, gpui::size(px(26.0), px(26.0)));
        let wrapped = second.top() >= first.bottom();
        let beside = second.left() == first.right() && second.top() == first.top();
        assert!(wrapped || beside, "{first:?} {second:?}");
    }
}
