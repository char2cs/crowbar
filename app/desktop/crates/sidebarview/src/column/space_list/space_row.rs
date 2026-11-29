use std::time::Duration;

use gpui::prelude::FluentBuilder as _;
use gpui::{
    AnyElement, App, ClickEvent, Context, Div, ElementId, InteractiveElement, IntoElement,
    MouseButton, ParentElement, Pixels, Point, SharedString, Stateful, StatefulInteractiveElement,
    Styled, Window, div, px,
};
use sidebar::{Project, ProjectTree, Row, RowKind};
use ui::{CubicBezier, Glide, Icon, IconName, Motion, Palette, Popover, Pose, Surface, Theme};

use crate::column::mark_view::{SPACE_TILE, mark_view};
use crate::column::space_icon::space_icon_editor;
use crate::panels::{hovered_by, ringed, row_focus, row_hover, row_shell, selected_look};
use crate::sidebar::{ICON_LARGE, ROW_HEIGHT, ROW_MARGIN_X, ROW_MARGIN_Y, Sidebar};

const ROOM_FOR_DOTS: f32 = 34.0;
const DOTS: f32 = 24.0;
const DOTS_RADIUS: f32 = 7.0;
const DOTS_RIGHT: f32 = 11.0;
const DOTS_TOP: f32 = 8.0;
const ANCHOR_INSET: f32 = 6.0;
const FADE: Duration = Duration::from_millis(120);
const SEPARATOR: &str = " · ";

pub(super) fn repositories(rows: &[Row]) -> String {
    let labels: Vec<&str> = rows
        .iter()
        .filter(|row| row.kind == RowKind::RepoHeader)
        .map(|row| row.label.as_str())
        .collect();
    labels.join(SEPARATOR)
}

fn keyed(
    part: &str,
    project: &Project,
) -> ElementId {
    ElementId::from(SharedString::from(format!(
        "{part}-{}",
        project.id.as_str()
    )))
}

fn marked_current(
    shell: Stateful<Div>,
    current: Pose,
    palette: &Palette,
) -> Stateful<Div> {
    if current == Pose::Off {
        let hover = palette.sidebar_tab_hover();
        return shell.hover(move |style| style.bg(hover));
    }
    selected_look(shell, palette)
}

fn surface_under(current: Pose) -> Surface {
    match current {
        Pose::On => Surface::Window,
        Pose::Off => Surface::Chrome,
    }
}

impl Sidebar {
    pub(super) fn space_row(
        &self,
        (space, current): (&(Project, ProjectTree), Pose),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let (project, tree) = space;
        let wrapper = keyed("space", project);
        let hover = row_hover(&wrapper, window, cx);
        let row = self.space_line((project, tree), current, cx);
        let dots = self.space_dots((project, current), (window, cx));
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
        (project, tree): (&Project, &ProjectTree),
        current: Pose,
        cx: &mut Context<'_, Self>,
    ) -> Stateful<Div> {
        let theme = *Theme::of(cx);
        let palette = &theme.palette(Surface::Chrome);
        let on_row = &theme.palette(surface_under(current));
        let selector = format!("space-row-{}", project.id.as_str());
        let repositories = repositories(&tree.rows);
        let shell = row_shell(keyed("space-row", project), 0, palette)
            .debug_selector(move || selector)
            .pr(px(ROOM_FOR_DOTS))
            .cursor_pointer()
            .child(mark_view(&project.mark, px(SPACE_TILE), on_row))
            .child(self.space_name(
                (project, current),
                repositories,
                (theme.mono_family(), on_row),
            ));
        let shell = marked_current(shell, current, palette);
        let (menu, picked) = (project.id.clone(), project.id.clone());
        let ask = cx.listener(move |this, at: &Point<Pixels>, window, cx| {
            this.open_space_menu((&menu, *at), window, cx);
        });
        let shell = ui::on_context_click(shell, move |at, window, cx| ask(&at, window, cx));
        shell.on_click(cx.listener(move |this, _, window, cx| {
            this.pick_from_list(picked.clone(), window, cx);
        }))
    }

    fn space_dots(
        &self,
        (project, current): (&Project, Pose),
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) -> Stateful<Div> {
        let hover = row_hover(&keyed("space", project), window, cx);
        let hovered = *hover.read(cx);
        let palette = &Theme::of(cx).palette(Surface::Chrome);
        let id = keyed("space-dots", project);
        let focus = row_focus(&id, window, cx);
        let rung = Pose::from(ui::Modality::rings(&focus, window, cx));
        let list = self.space_list.as_ref();
        let menu = Pose::from(list.is_some_and(|list| list.menu_is_open_for(&project.id)));
        let wanted = [current, hovered, menu, rung].contains(&Pose::On);
        let target = f32::from(u8::from(wanted));
        let opacity = self.faded((&id, target), window, cx);
        let ink = match current {
            Pose::On => palette.sidebar_selected_foreground(),
            Pose::Off => palette.foreground(),
        };
        let soft = palette.sidebar_element_hover();
        let (selector, target) = (id.to_string(), project.id.clone());
        let button = div().id(id).debug_selector(move || selector);
        ringed(button, &focus, palette, rung)
            .absolute()
            .right(px(DOTS_RIGHT))
            .top(px(DOTS_TOP))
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
            .child(Icon::new(IconName::DotsThree).size(ICON_LARGE).color(ink))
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
        let handle = self.space_list.as_ref()?.icon_handle(&project.id)?;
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
            .top(px(ROW_MARGIN_Y + ROW_HEIGHT));
        Some(anchor.child(popover))
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{
        Bounds, Hsla, Pixels, ScaledPixels, TestAppContext, VisualTestContext, Window, point, rgb,
    };
    use sidebar::{ActiveSpace as _, DemoShell, ProjectId};
    use ui::SpaceTint;

    use super::*;
    use crate::test_support::prelude::open;

    const SETTLED: Duration = Duration::from_secs(5);

    fn inks_in(
        cx: &mut VisualTestContext,
        selector: &'static str,
    ) -> Vec<Hsla> {
        let row = cx.debug_bounds(selector).expect(selector);
        cx.update(|window, _| drawn_within(window, row))
    }

    fn drawn_within(
        window: &Window,
        row: Bounds<Pixels>,
    ) -> Vec<Hsla> {
        let scale = window.scale_factor();
        let logical = |at: ScaledPixels| px(at.as_f32() / scale);
        let sprites = window.rendered_scene().monochrome_sprites.iter();
        let placed = sprites.map(|sprite| (sprite.bounds.origin, sprite.color));
        let within = placed.filter(|(at, _)| row.contains(&point(logical(at.x), logical(at.y))));
        within.map(|(_, color)| color).collect()
    }

    #[gpui::test]
    fn nothing_on_the_current_space_s_pill_is_drawn_in_the_gradient_s_ink(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        let chrome = cx.update(|_, cx| {
            let tint =
                SpaceTint::of(rgb(0x0033_6699), ui::Appearance::Dark).with_ink(rgb(0x00ff_ffff));
            let light = Theme::of(cx).with_mode(ui::ThemeMode::Light);
            let theme = light.with_tint(tint);
            theme.install(cx);
            theme.palette(Surface::Chrome).foreground()
        });
        sidebar.update_in(cx, Sidebar::toggle_space_list);
        cx.run_until_parked();
        cx.executor().advance_clock(SETTLED);
        cx.update(Window::simulate_next_frame);
        cx.run_until_parked();
        let inks = inks_in(cx, "space-row-inv");
        let drawn: Vec<_> = inks.iter().filter(|ink| ink.a > 0.0).collect();
        assert!(!drawn.is_empty(), "the row draws its icon");
        assert!(!drawn.contains(&&chrome), "{drawn:?}");
    }

    #[test]
    fn the_sub_line_names_the_space_s_repositories() {
        let data = DemoShell::rich();
        let tree = data.tree(&ProjectId::from("inv"));
        assert_eq!(repositories(&tree.rows), "demo");
        let twice: Vec<_> = tree.rows.iter().chain(&tree.rows).cloned().collect();
        assert_eq!(repositories(&twice), "demo · demo");
        assert_eq!(repositories(&[]), "");
    }
}
