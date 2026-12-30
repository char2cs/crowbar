pub(super) mod clicks;
mod drag_payload;
mod editable_mark;
mod glyph_box;
mod presence_look;

use std::rc::Rc;
use std::time::Instant;

use crate::chrome::{Rotation, badges_view};
use gpui::prelude::FluentBuilder;
use gpui::{
    AnyElement, App, ElementId, InteractiveElement, IntoElement, ParentElement, RenderOnce,
    SharedString, Stateful, Styled, WeakEntity, Window, div, px,
};
use sidebar::{Attention, Expansion, Row};
use slotview::Badges;
use ui::{Palette, Pose, Surface, Tooltip};

use crate::panels::chats::reorder::GhostBuild;
use crate::panels::chats::reorder::draggable;
use crate::panels::chats::reorder::{RowDrag, tracked};
use crate::panels::chats::row_elements::ClusterSpec;
use crate::panels::chats::row_elements::Look;
use crate::panels::chats::row_elements::RowBounds;
use crate::panels::chats::row_elements::RowGestures;
use crate::panels::chats::row_elements::RowInput;
use crate::panels::chats::row_elements::Timing;
use crate::panels::chats::row_elements::Trailing;
use crate::panels::chats::row_elements::attention_dot;
use crate::panels::chats::row_elements::cluster;
use crate::panels::chats::row_elements::label;
use crate::panels::chats::row_elements::off_tooltip;
use crate::panels::chats::row_elements::resting_caret;
use crate::panels::chats::row_elements::row_spinner;
use crate::panels::chats::row_elements::{GAP, row_shell};
use crate::panels::chats::row_elements::{hovered_by, row_hover, wash_share};
use crate::panels::chats::row_elements::{ringed, row_focus};
use crate::panels::chats::row_kinds::operation::{explained_failure, under_heading};
use crate::panels::chats::row_kinds::tree_row::clicks::{open_on_click, pick_on_click, with_menu};
use crate::panels::chats::row_kinds::tree_row::glyph_box::glyph_box;
use crate::panels::chats::row_kinds::tree_row::presence_look::{ink_surface, presented};
use crate::panels::chats::tree::resting_share;
use crate::sidebar::{RowHandler, Sidebar};

const GREYED_OPACITY: f32 = 0.5;

#[derive(IntoElement)]
pub(crate) struct TreeRow {
    pub(crate) row: Rc<Row>,
    pub(crate) expansion: Expansion,
    pub(crate) unfolded: f32,
    pub(crate) input: Option<RowInput>,
    pub(crate) handler: RowHandler,
    pub(crate) drag: RowDrag,
    pub(crate) bounds: RowBounds,
    pub(crate) width: f32,
    pub(crate) icon_editing: Option<WeakEntity<Sidebar>>,
    pub(crate) gestures: RowGestures,
    pub(crate) rotation: Option<(Rotation, Instant)>,
    pub(crate) reason_lines: u8,
    pub(crate) inside: Attention,
}

impl TreeRow {
    pub(crate) fn picked(
        (row, expansion): (Row, Expansion),
        handler: RowHandler,
        bounds: RowBounds,
    ) -> Self {
        Self {
            row: Rc::new(row),
            expansion,
            unfolded: resting_share(expansion),
            input: None,
            handler,
            drag: RowDrag::default(),
            bounds,
            width: 0.0,
            icon_editing: None,
            gestures: RowGestures::Pick,
            rotation: None,
            reason_lines: 0,
            inside: Attention::Quiet,
        }
    }

    fn timing(
        &self,
        cx: &App,
    ) -> Option<Timing> {
        let motion = ui::Motion::of(cx);
        self.rotation.map(|(rotation, now)| (rotation, now, motion))
    }

    fn shows_buttons(
        &self,
        pose: Pose,
    ) -> bool {
        let kept = buttons_shown(self.input.as_ref().map(|input| input.trailing));
        let own = self.gestures == RowGestures::Own;
        own && kept && self.drag.ghost.is_none() && pose == Pose::On
    }

    fn trailing(
        &self,
        spec: &ClusterSpec<'_>,
        pose: Pose,
    ) -> Option<gpui::Div> {
        if self.shows_buttons(pose) {
            return Some(cluster(spec));
        }
        let own = self.gestures == RowGestures::Own;
        own.then(|| resting_caret(spec)).flatten()
    }

    fn named(
        &self,
        (mono, palette): (&'static str, &Palette),
        cx: &App,
    ) -> Vec<AnyElement> {
        let look = Look::new(mono, palette, self.timing(cx));
        let mut named = vec![label(&self.row, self.input.as_ref(), &look).into_any_element()];
        let badges = trailing_badges(&self.row, (mono, palette));
        named.extend(badges.map(IntoElement::into_any_element));
        let dot = attention_dot(self.inside, palette);
        named.extend(dot.map(IntoElement::into_any_element));
        named
    }

    fn laid_out(
        &self,
        shell: Stateful<gpui::Div>,
        content: Vec<AnyElement>,
        palette: &Palette,
    ) -> Stateful<gpui::Div> {
        if self.reason_lines == 0 {
            return shell.children(content);
        }
        let heading = div().flex().flex_none().items_center().gap(px(GAP));
        let heading = heading.children(content);
        let explained = explained_failure(&self.row, self.reason_lines, palette);
        under_heading(shell, heading, (explained, self.reason_lines))
    }

    fn with_gestures(
        &self,
        shell: Stateful<gpui::Div>,
    ) -> Stateful<gpui::Div> {
        if self.gestures == RowGestures::Pick {
            return pick_on_click(shell, self.row.id.clone(), Rc::clone(&self.handler));
        }
        let live = self.input.is_none() && self.drag.ghost.is_none();
        let shell = tracked(shell, &self.row.id, &self.bounds);
        let payload = drag_payload::of(&self.row);
        let ghost = ghost_of(Rc::clone(&self.row), self.expansion, self.width);
        let handler = Rc::clone(&self.handler);
        let shell = shell.when(live, move |d| draggable(d, payload, ghost, &handler));
        let shell = with_menu(shell, &self.row.id, &self.handler);
        let (row, handler) = (Rc::clone(&self.row), Rc::clone(&self.handler));
        shell.when(live, move |d| open_on_click(d, row, handler))
    }
}

impl RenderOnce for TreeRow {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let theme = self.drag.theme(window, cx);
        let chrome = theme.palette(Surface::Chrome);
        let palette = &theme.palette(ink_surface(self.row.presence));
        let group = SharedString::from(format!("row-{}", self.row.id.as_str()));
        let off_id = ElementId::from(SharedString::from(format!("off-{group}")));
        let spec = ClusterSpec {
            row: &self.row,
            group: group.clone(),
            unfolded: self.unfolded,
            palette,
            handler: Rc::clone(&self.handler),
        };
        let id = ElementId::from(group.clone());
        let focus = row_focus(&id, window, cx);
        let hover = row_hover(&id, window, cx);
        let buttons = self.trailing(&spec, *hover.read(cx));
        let share = wash_share(&hover, window, cx);
        let shell = row_shell(id, self.row.depth, palette);
        let shell = presented(shell, (self.row.presence, share), &chrome);
        let editing = self.icon_editing.clone();
        let glyph = glyph_box((&self.row, self.expansion), editing, palette);
        let spinner = row_spinner(&self.row, palette);
        let rung = Pose::from(ui::Modality::rings(&focus, window, cx));
        let shell = ringed(hovered_by(shell, &hover), &focus, &chrome, rung).group(group);
        let mut content = Vec::new();
        content.extend(glyph.map(IntoElement::into_any_element));
        content.extend(self.named((theme.mono_family(), palette), cx));
        content.extend(spinner.map(IntoElement::into_any_element));
        content.extend(buttons.map(IntoElement::into_any_element));
        let shell = self.laid_out(shell, content, palette);
        let shell = self.drag.style(shell, &chrome);
        let shell = self.with_gestures(shell);
        explained_when_off(shell, &self.row, off_id)
    }
}

fn explained_when_off(
    shell: Stateful<gpui::Div>,
    row: &Row,
    off_id: ElementId,
) -> AnyElement {
    match off_tooltip(row).filter(|_| row.greyed) {
        Some(reason) => {
            Tooltip::new(off_id, reason, shell.opacity(GREYED_OPACITY)).into_any_element()
        },
        None => shell.into_any_element(),
    }
}

fn trailing_badges(
    row: &Row,
    look: (&'static str, &Palette),
) -> Option<gpui::Div> {
    let badges = Badges::new(&row.badges);
    let drawn = badges.trailing().any(|badge| badge.text.is_some());
    drawn.then(|| badges_view(&badges, look.1, look.0).opacity(badges.opacity()))
}

fn buttons_shown(input: Option<Trailing>) -> bool {
    input.is_none_or(|trailing| trailing == Trailing::Kept)
}

fn ghost_of(
    row: Rc<Row>,
    expansion: Expansion,
    width: f32,
) -> GhostBuild {
    Rc::new(move |_, _| ghost_row(&row, expansion, width).into_any_element())
}

fn ghost_row(
    row: &Rc<Row>,
    expansion: Expansion,
    width: f32,
) -> TreeRow {
    TreeRow {
        row: Rc::clone(row),
        expansion,
        unfolded: resting_share(expansion),
        input: None,
        handler: Rc::new(|_, _, _| {}),
        drag: RowDrag::lifted(width),
        bounds: RowBounds::default(),
        width,
        icon_editing: None,
        gestures: RowGestures::Own,
        rotation: None,
        reason_lines: 0,
        inside: Attention::Quiet,
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Modifiers, MouseButton, TestAppContext, point, px};

    use super::*;
    use sidebar::Activity;
    use sidebar::Presence;
    use ui::Theme;

    use crate::sidebar::{INDENT_STEP, ROW_MARGIN_X};

    use crate::test_support::{chat, measure, mount, recording_handler};

    const BUTTONS: [(Option<Trailing>, bool); 3] = [
        (None, true),
        (Some(Trailing::Kept), true),
        (Some(Trailing::Hidden), false),
    ];

    #[test]
    fn a_rename_keeps_the_hover_buttons_and_a_branch_name_hides_them() {
        for (input, shown) in BUTTONS {
            assert_eq!(buttons_shown(input), shown, "{input:?}");
        }
    }

    #[test]
    fn the_ghost_holds_the_row_it_was_lifted_from_rather_than_a_copy() {
        let row = Rc::new(chat("Refactor"));
        let _ghost = ghost_of(Rc::clone(&row), Expansion::Expanded, 180.0);
        assert_eq!(Rc::strong_count(&row), 2);
    }

    #[gpui::test]
    fn the_ghost_is_the_bare_row_without_the_list_margins(cx: &mut TestAppContext) {
        let ghost = ghost_of(Rc::new(chat("Refactor")), Expansion::Expanded, 180.0);
        let bounds = measure(cx, move |window, cx| ghost(window, cx));
        assert_eq!(f32::from(bounds.size.height), 36.0);
    }

    #[gpui::test]
    fn the_ghost_under_the_pointer_takes_no_part_in_the_drag(cx: &mut TestAppContext) {
        let (handler, seen) = recording_handler();
        let cx = mount(cx, move |_, _| TreeRow {
            row: Rc::new(chat("Refactor")),
            expansion: Expansion::Expanded,
            unfolded: 1.0,
            input: None,
            drag: RowDrag::lifted(294.0),
            bounds: RowBounds::default(),
            width: 294.0,
            handler: Rc::clone(&handler),
            icon_editing: None,
            gestures: RowGestures::Own,
            rotation: None,
            reason_lines: 0,
            inside: Attention::Quiet,
        });
        let none = Modifiers::none();
        let start = point(px(40.0), px(18.0));
        cx.simulate_mouse_down(start, MouseButton::Left, none);
        cx.simulate_mouse_move(point(px(80.0), px(18.0)), MouseButton::Left, none);
        cx.simulate_mouse_move(point(px(120.0), px(18.0)), MouseButton::Left, none);
        cx.simulate_mouse_up(point(px(120.0), px(18.0)), MouseButton::Left, none);
        assert!(seen.borrow().is_empty(), "the ghost reports nothing");
    }

    #[gpui::test]
    fn a_row_is_the_spec_height_plus_its_vertical_margin(cx: &mut TestAppContext) {
        let (handler, _) = recording_handler();
        let bounds = measure(cx, move |_, _| TreeRow {
            row: Rc::new(chat("Refactor")),
            expansion: Expansion::Expanded,
            unfolded: 1.0,
            input: None,
            drag: RowDrag::default(),
            bounds: RowBounds::default(),
            width: 294.0,
            handler: Rc::clone(&handler),
            icon_editing: None,
            gestures: RowGestures::Own,
            rotation: None,
            reason_lines: 0,
            inside: Attention::Quiet,
        });
        assert_eq!(f32::from(bounds.size.height), 40.0);
    }

    fn mounted(
        cx: &mut TestAppContext,
        row: Row,
    ) -> &mut gpui::VisualTestContext {
        let row = Rc::new(row);
        let (handler, _) = recording_handler();
        mount(cx, move |_, _| TreeRow {
            row: Rc::clone(&row),
            expansion: Expansion::Expanded,
            unfolded: 1.0,
            input: None,
            drag: RowDrag::default(),
            bounds: RowBounds::default(),
            width: 294.0,
            handler: Rc::clone(&handler),
            icon_editing: None,
            gestures: RowGestures::Own,
            rotation: None,
            reason_lines: 0,
            inside: Attention::Quiet,
        })
    }

    const INSIDE: f32 = 7.0;

    fn working(mut row: Row) -> Row {
        row.activity = Activity::Working;
        row
    }

    fn drawn(
        cx: &mut gpui::VisualTestContext,
        selector: &'static str,
    ) -> gpui::Bounds<gpui::Pixels> {
        cx.debug_bounds(selector).unwrap_or_default()
    }

    #[gpui::test]
    fn a_thread_row_has_no_glyph_and_its_title_takes_the_space(cx: &mut TestAppContext) {
        let cx = mounted(cx, chat("Refactor"));
        assert_eq!(cx.debug_bounds("row-glyph"), None);
        let inset = ROW_MARGIN_X + INDENT_STEP + INSIDE;
        assert_eq!(f32::from(drawn(cx, "row-label").left()), inset);
    }

    #[gpui::test]
    fn a_working_rows_spinner_sits_at_the_right_end(cx: &mut TestAppContext) {
        let cx = mounted(cx, working(chat("Refactor")));
        let spinner = drawn(cx, "row-spinner");
        assert_eq!(f32::from(spinner.right()), 294.0 - ROW_MARGIN_X - INSIDE);
        assert!(spinner.left() >= drawn(cx, "row-label").right());
    }

    #[gpui::test]
    fn on_hover_the_spinner_leads_the_buttons(cx: &mut TestAppContext) {
        let cx = mounted(cx, working(chat("Refactor")));
        cx.simulate_mouse_move(point(px(40.0), px(18.0)), None, Modifiers::none());
        cx.run_until_parked();
        let spinner = drawn(cx, "row-spinner");
        let buttons = drawn(cx, "row-buttons");
        assert!(buttons.size.width > px(0.0), "hovered");
        assert_eq!(f32::from(buttons.left() - spinner.right()), 6.0);
    }

    #[gpui::test]
    fn a_working_folder_row_keeps_its_glyph(cx: &mut TestAppContext) {
        let row = working(Row::new("l", sidebar::RowKind::Folder, 0, "main"));
        let cx = mounted(cx, row);
        assert!(cx.debug_bounds("row-glyph").is_some());
        assert!(drawn(cx, "row-spinner").left() > drawn(cx, "row-label").left());
    }

    fn parent(
        kind: sidebar::RowKind,
        view: Option<&str>,
    ) -> Row {
        let mut row = Row::new("p", kind, 0, "src");
        row.nesting = sidebar::Nesting::Parent;
        row.view = view.map(str::to_owned);
        row
    }

    #[gpui::test]
    fn a_row_that_only_unfolds_shows_its_caret_without_a_hover(cx: &mut TestAppContext) {
        let cases = [
            (parent(sidebar::RowKind::Folder, None), true),
            (parent(sidebar::RowKind::Folder, Some("board")), false),
            (parent(sidebar::RowKind::Chat, None), false),
        ];
        for (row, shown) in cases {
            let said = format!("{:?} {:?}", row.kind, row.view);
            let cx = mounted(&mut *cx, row);
            assert_eq!(cx.debug_bounds("row-caret").is_some(), shown, "{said}");
        }
    }

    #[gpui::test]
    fn a_row_shows_a_dot_for_the_worst_of_what_is_folded_away(cx: &mut TestAppContext) {
        let cases = [
            (Attention::Quiet, None),
            (Attention::Waiting, Some("attention-waiting")),
            (Attention::Failed, Some("attention-failed")),
        ];
        for (inside, shown) in cases {
            let (handler, _) = recording_handler();
            let row = Rc::new(parent(sidebar::RowKind::Folder, None));
            let cx = mount(&mut *cx, move |_, _| {
                let mut drawn = TreeRow::picked(
                    ((*row).clone(), Expansion::Collapsed),
                    Rc::clone(&handler),
                    RowBounds::default(),
                );
                drawn.inside = inside;
                drawn
            });
            let found: Vec<&str> = ["attention-waiting", "attention-failed"]
                .into_iter()
                .filter(|dot| cx.debug_bounds(dot).is_some())
                .collect();
            assert_eq!(found, shown.into_iter().collect::<Vec<_>>(), "{inside:?}");
        }
    }

    fn dressing(cx: &mut gpui::VisualTestContext) -> (bool, usize, usize) {
        cx.update(|window, cx| {
            let fill = Theme::of(window, cx)
                .palette(Surface::Chrome)
                .sidebar_selected();
            let scene = window.rendered_scene();
            let mut quads = scene.quads.iter();
            let filled = quads.any(|quad| quad.background.as_solid() == Some(fill));
            let edged = scene.quads.iter().filter(|quad| quad.border_color.a > 0.0);
            (filled, edged.count(), scene.shadows.len())
        })
    }

    fn assert_bare_fill(
        cx: &mut TestAppContext,
        mode: ui::ThemeMode,
        presence: Presence,
    ) {
        let mut row = chat("Refactor");
        row.presence = presence;
        let cx = mounted(cx, row);
        cx.update(|window, cx| {
            Theme::app(cx).with_mode(mode).install(cx);
            window.refresh();
        });
        cx.run_until_parked();
        let filled = presence == Presence::Current;
        assert_eq!(dressing(cx), (filled, 0, 0), "{mode:?} {presence:?}");
    }

    #[gpui::test]
    fn the_current_row_is_a_bare_fill_without_outline_or_shadow(cx: &mut TestAppContext) {
        for (mode, presence) in [
            (ui::ThemeMode::Light, Presence::Absent),
            (ui::ThemeMode::Light, Presence::Current),
            (ui::ThemeMode::Dark, Presence::Absent),
            (ui::ThemeMode::Dark, Presence::Current),
        ] {
            assert_bare_fill(cx, mode, presence);
        }
    }
}
