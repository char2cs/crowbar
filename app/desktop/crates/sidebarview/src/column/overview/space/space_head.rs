mod row_actions;
mod space_menu;
mod space_name;

use std::time::Duration;

use gpui::prelude::FluentBuilder as _;
use gpui::{
    AnyElement, App, ClickEvent, Context, Div, ElementId, InteractiveElement, IntoElement,
    MouseButton, ParentElement, Pixels, Point, SharedString, Stateful, StatefulInteractiveElement,
    Styled, Window, div, px,
};
use sidebar::{Attention, Project};
use ui::{
    ClickTarget as _, CubicBezier, Glide, Icon, IconName, Motion, Palette, Popover, Pose, Surface,
    Theme, Tooltip,
};

use crate::column::mark::{SPACE_TILE, mark_view};
use crate::column::space::space_icon::space_icon_editor;
use crate::panels::{
    attention_dot, hovered_by, ringed, row_focus, row_hover, row_shell, washed_on_hover,
};
use crate::sidebar::{ICON_LARGE, ROW_MARGIN_X, ROW_MARGIN_Y, Sidebar, row_height};

const ROOM_FOR_DOTS: f32 = 34.0;
const DOTS: f32 = 24.0;
const DOTS_RADIUS: f32 = 7.0;
const DOTS_RIGHT: f32 = 11.0;
const DOTS_TOP: f32 = 8.0;
const ANCHOR_INSET: f32 = 6.0;
const FADE: Duration = Duration::from_millis(120);

fn keyed(
    part: &str,
    project: &Project,
) -> ElementId {
    ElementId::from(SharedString::from(format!(
        "{part}-{}",
        project.id.as_str()
    )))
}

impl Sidebar {
    pub(crate) fn space_head(
        &mut self,
        project: &Project,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let wrapper = keyed("space", project);
        let hover = row_hover(&wrapper, window, cx);
        let inside = self.space_attention(project);
        let row = self.space_line((project, inside), window, cx);
        let dots = self.space_dots(project, (window, cx));
        let shell = div()
            .id(wrapper)
            .relative()
            .flex_none()
            .child(row)
            .child(dots)
            .children(self.icon_anchor(project, cx));
        hovered_by(shell, &hover).into_any_element()
    }

    fn space_line(
        &self,
        (project, inside): (&Project, Attention),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Stateful<Div> {
        let theme = Theme::of(window, cx);
        let palette = &theme.palette(Surface::Chrome);
        let selector = format!("space-row-{}", project.id.as_str());
        let shell = washed_on_hover(row_shell(keyed("space-row", project), 0, palette), palette)
            .debug_selector(move || selector)
            .flex_none()
            .pr(px(ROOM_FOR_DOTS))
            .cursor_pointer()
            .child(dotted_mark((project, inside), palette))
            .child(self.space_name(project, (theme.mono_family(), palette)));
        let menu = project.id.clone();
        let ask = cx.listener(move |this, at: &Point<Pixels>, window, cx| {
            this.open_space_menu((&menu, *at), window, cx);
        });
        let shell = ui::on_context_click(shell, move |at, window, cx| ask(&at, window, cx));
        let picked = (project.host.clone(), project.id.clone());
        shell.on_click(cx.listener(move |this, _, _, cx| {
            this.pick_listed(picked.clone(), cx);
        }))
    }

    fn space_dots(
        &self,
        project: &Project,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) -> Div {
        let hover = row_hover(&keyed("space", project), window, cx);
        let hovered = *hover.read(cx);
        let palette = &Theme::of(window, cx).palette(Surface::Chrome);
        let id = keyed("space-dots", project);
        let focus = row_focus(&id, window, cx);
        let rung = Pose::from(ui::Modality::rings(&focus, window, cx));
        let view = self.overview.as_ref();
        let menu = Pose::from(view.is_some_and(|view| view.menu_is_open_for(&project.id)));
        let wanted = [hovered, menu, rung].contains(&Pose::On);
        let target = f32::from(u8::from(wanted));
        let opacity = self.faded((&id, target), window, cx);
        let soft = palette.sidebar_element_hover();
        let (selector, target) = (id.to_string(), project.id.clone());
        let button = div().id(id.clone()).debug_selector(move || selector);
        let button = ringed(button, &focus, palette, rung)
            .flex()
            .items_center()
            .justify_center()
            .size(px(DOTS))
            .rounded(px(DOTS_RADIUS))
            .cursor_pointer()
            .opacity(opacity)
            .hover(move |style| style.bg(soft))
            .when(menu == Pose::On, move |button| button.bg(soft))
            .on_mouse_down(MouseButton::Left, |_, _, cx| cx.stop_propagation())
            .on_click(cx.listener(move |this, event: &ClickEvent, window, cx| {
                this.open_space_menu((&target, event.position()), window, cx);
            }))
            .child(
                Icon::new(IconName::DotsThree)
                    .size(ICON_LARGE)
                    .color(palette.foreground()),
            )
            .click_target();
        placed_dots((id, &project.name), button)
    }

    fn faded(
        &self,
        (id, target): (&ElementId, f32),
        window: &mut Window,
        cx: &mut App,
    ) -> f32 {
        let now = self.clock.now();
        let state = window.use_keyed_state((id.clone(), "fade"), cx, |_, _| {
            Glide::resting(target, FADE, CubicBezier::DEFAULT)
        });
        let motion = Motion::of(cx);
        let glide = state.update(cx, |glide, _| {
            glide.go_to(target, now, motion);
            *glide
        });
        if glide.is_running(now, motion) {
            window.request_animation_frame();
        }
        glide.value(now, motion)
    }

    fn icon_anchor(
        &self,
        project: &Project,
        cx: &mut Context<'_, Self>,
    ) -> Option<Div> {
        let handle = self.overview.as_ref()?.icon_handle(&project.id)?;
        let current = self.data.space_icon(&project.id);
        let (sidebar, id) = (cx.weak_entity(), project.id.clone());
        let popover = Popover::new(keyed("space-icon", project), div(), move |window, cx| {
            let editor = space_icon_editor((window, cx), (&sidebar, &id));
            editor.update(cx, |editor, _| editor.current = current.clone());
            editor
        })
        .tracked(handle);
        let anchor = div()
            .absolute()
            .left(px(ROW_MARGIN_X + ANCHOR_INSET))
            .top(px(ROW_MARGIN_Y + row_height(Theme::app(cx).ui_scale())));
        Some(anchor.child(popover))
    }
}

fn dotted_mark(
    (project, inside): (&Project, Attention),
    palette: &Palette,
) -> Div {
    let dot = attention_dot(inside, palette).map(|dot| dot.absolute().top_0().right_0());
    div()
        .relative()
        .flex_none()
        .child(mark_view(&project.mark, px(SPACE_TILE), palette))
        .children(dot)
}

fn placed_dots(
    (id, space): (ElementId, &str),
    button: Stateful<Div>,
) -> Div {
    let tipped = Tooltip::new(id, format!("More actions for {space}"), button);
    div()
        .absolute()
        .right(px(DOTS_RIGHT))
        .top(px(DOTS_TOP))
        .child(tipped)
}

#[cfg(test)]
mod tests {
    use gpui::VisualTestContext;
    use ui::Motion;

    use crate::test_support::prelude::*;
    use crate::test_support::{hover, press};

    fn still(cx: &mut VisualTestContext) {
        cx.update(|_, cx| cx.set_global(Motion::reduced()));
    }

    #[gpui::test]
    fn the_dots_of_a_space_row_say_what_they_open(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::rich());
        still(cx);
        press(cx, "space-button");
        hover(cx, "space-dots-website");
        assert!(cx.debug_bounds("tooltip-space-dots-website").is_some());
    }

    #[gpui::test]
    fn a_space_row_wears_the_dot_of_its_space(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        still(cx);
        let mut row = sidebar::Row::new("r", sidebar::RowKind::Folder, 0, "run");
        row.attention = sidebar::Attention::Failed;
        recorder.fill("website", vec![row]);
        sidebar.update(cx, |this, _| this.listed.clear());
        press(cx, "space-button");
        let line = cx.debug_bounds("space-row-website").expect("the space row");
        let dot = cx.debug_bounds("attention-failed").expect("a dot");
        assert!(line.intersects(&dot), "{line:?} {dot:?}");
    }

    #[gpui::test]
    fn picking_a_space_selects_it_and_closes_the_view(cx: &mut TestAppContext) {
        let (recorder, _, cx) = open(cx, DemoShell::rich());
        still(cx);
        press(cx, "space-button");
        press(cx, "space-row-website");
        let picked = Command::SelectProject(ProjectId::from("website"));
        assert_eq!(recorder.sent(), vec![picked]);
        assert!(cx.debug_bounds("space-search").is_none());
    }

    #[gpui::test]
    fn picking_the_current_space_only_closes(cx: &mut TestAppContext) {
        let (recorder, _, cx) = open(cx, DemoShell::rich());
        still(cx);
        press(cx, "space-button");
        press(cx, "space-row-inv");
        assert_eq!(recorder.sent(), vec![]);
        assert!(cx.debug_bounds("space-search").is_none());
    }
}
