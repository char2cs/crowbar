pub(crate) mod badges;
pub(crate) mod file_glyph;
mod glyph;
mod row_name;
mod tree_guides;
pub(crate) mod tree_look;

pub(crate) use row_name::{MOVED_OR_DELETED, THIS_FOLDER, cannot_read};
pub(crate) use tree_look::TreeLook;

use gpui::prelude::FluentBuilder;
use gpui::{
    App, ClickEvent, Div, ElementId, FontWeight, InteractiveElement, IntoElement, MouseButton,
    ParentElement, RenderOnce, SharedString, Stateful, StatefulInteractiveElement, Styled, Window,
    div, px,
};
use sidebar::{Command, CopyNote, Expansion, FileDrop, FileKind, Intent, MenuScope};
use slotview::Badges;
use ui::{ClickTarget as _, ContextMenu, Icon, IconName, Palette, Surface, Theme, radius};

use crate::panels::chats::RowInput;
use crate::panels::chats::{ringed, row_focus};
use crate::panels::explorer::action::file_menu;
use crate::panels::explorer::action::{drop_directory, file_draggable, on_drop};
use crate::panels::explorer::search::highlight;
use crate::panels::explorer::tree::FileTreeEntry;
use crate::panels::explorer::tree::file_tree_row::badges::{labelled, trailing};
pub use crate::panels::explorer::tree::file_tree_row::file_glyph::FileGlyph;
pub(crate) use crate::panels::explorer::tree::file_tree_row::glyph::{glyph, pictured};
use crate::panels::explorer::tree::file_tree_row::row_name::{shown_name, shut_lines};
pub(crate) use crate::panels::explorer::tree::file_tree_row::tree_guides::tree_guides;
use crate::panels::washed_on_hover;
use crate::sidebar::{ICON_MEDIUM, ICON_TINY, SCALED_BODY, SCALED_SMALL, SPACE_SM};
use crate::sidebar::{RowAction, RowHandler, claim_press};

const BASE_PADDING: f32 = 6.0;
const MATCH_TINT: f32 = 0.07;
const CUT_OPACITY: f32 = 0.4;
const COPIED_INK: u32 = 0x0022_c55e;

#[derive(IntoElement)]
pub(crate) struct FileTreeRow {
    pub(crate) entry: FileTreeEntry,
    pub(crate) neighbours: (u8, u8),
    pub(crate) input: Option<RowInput>,
    pub(crate) selected: bool,
    pub(crate) cut: bool,
    pub(crate) note: Option<CopyNote>,
    pub(crate) target: Option<FileDrop>,
    pub(crate) look: TreeLook,
    pub(crate) scope: std::rc::Rc<MenuScope>,
    pub(crate) handler: RowHandler,
}

impl FileTreeRow {
    fn filled(
        &self,
        row: Stateful<Div>,
        matched: Option<&(String, std::ops::Range<usize>)>,
        palette: &Palette,
    ) -> Stateful<Div> {
        let row = row.when(self.selected, |row| {
            row.bg(palette.sidebar_element_idle())
                .debug_selector(|| "file-selected".to_owned())
        });
        let row = row.when(matched.is_some() && !self.selected, |row| {
            row.bg(palette.accent().opacity(MATCH_TINT))
        });
        let resting = !self.selected && self.target.is_none();
        let row = row.when(resting, |row| washed_on_hover(row, palette));
        row.when(self.target.is_some(), |row| {
            row.bg(palette.sidebar_drop_nest())
                .border_color(palette.sidebar_drop_nest_edge())
                .text_color(palette.foreground())
                .debug_selector(|| "file-drop-target".to_owned())
        })
    }
}

impl RenderOnce for FileTreeRow {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let mono = Theme::of(window, cx).mono_family();
        let palette = &Theme::of(window, cx).palette(Surface::Chrome);
        let entry = self.entry.clone();
        if entry.kind == FileKind::Unreadable {
            return shut_row(&entry, (&self.look, palette));
        }
        let id = ElementId::from(SharedString::from(format!("file-{}", entry.path)));
        let matched = matched_range(&entry.name, &self.look);
        let name = shown_name(
            (&entry, self.input.as_ref()),
            matched.as_ref(),
            (mono, palette),
        );
        let pictured = pictured(&entry, self.input.as_ref());
        let focus = row_focus(&id, window, cx);
        let shaped = frame(id, &entry, (&self.look, palette));
        let tinted = self.filled(shaped, matched.as_ref(), palette);
        let badges = Badges::new(&entry.badges);
        let drawn = trailing(&badges, (mono, palette));
        let guides = tree_guides((entry.depth, self.neighbours), (&self.look, palette));
        let rung = ui::Pose::from(ui::Modality::rings(&focus, window, cx));
        let row = ringed(tinted, &focus, palette, rung)
            .when(self.cut, |row| row.italic().opacity(CUT_OPACITY))
            .children(guides)
            .child(chevron(&pictured, palette))
            .child(glyph(&pictured, (&self.look, palette), cx))
            .child(labelled(name, drawn))
            .children(self.note.map(copy_note))
            .on_drop(on_drop(&self.handler, drop_directory(&entry)))
            .on_click(select_then(&self.handler, entry.clone()));
        let slot = slot_of(&entry.path);
        if self.input.is_some() {
            return slot.child(row);
        }
        let row = file_draggable(row, (&entry, self.scope.chat.as_deref()), &self.handler);
        let menu = file_menu(&entry, &self.scope, &self.handler);
        slot.h(px(self.look.height))
            .child(ContextMenu::new(menu_id(&entry), row, menu))
    }
}

fn shut_row(
    entry: &FileTreeEntry,
    (look, palette): (&TreeLook, &Palette),
) -> Div {
    let pad = px(BASE_PADDING + f32::from(entry.depth) * look.indent);
    slot_of(&entry.path)
        .h(px(look.height))
        .justify_center()
        .px(SPACE_SM)
        .child(shut_lines(pad, palette))
}

fn slot_of(path: &str) -> Div {
    div()
        .flex()
        .flex_col()
        .w_full()
        .debug_selector(|| format!("file-row-{path}"))
}

fn copy_note(note: CopyNote) -> Div {
    div()
        .flex_none()
        .text_size(SCALED_SMALL)
        .text_color(gpui::rgb(COPIED_INK))
        .child(note.text())
}

fn menu_id(entry: &FileTreeEntry) -> SharedString {
    SharedString::from(format!("file-menu-{}", entry.path))
}

pub(crate) fn frame(
    id: ElementId,
    entry: &FileTreeEntry,
    (look, palette): (&TreeLook, &Palette),
) -> Stateful<Div> {
    div()
        .id(id)
        .flex()
        .items_center()
        .gap(SPACE_SM)
        .min_h(px(look.height))
        .mx(SPACE_SM)
        .pl(px(BASE_PADDING + f32::from(entry.depth) * look.indent))
        .pr(SPACE_SM)
        .rounded(radius::LG)
        .border_1()
        .border_color(gpui::transparent_black())
        .text_size(SCALED_BODY)
        .font_weight(FontWeight::MEDIUM)
        .text_color(palette.foreground())
        .opacity(Badges::new(&entry.badges).opacity())
        .cursor_pointer()
        .on_mouse_down(MouseButton::Left, claim_press)
        .click_target()
}

fn select_then(
    handler: &RowHandler,
    entry: FileTreeEntry,
) -> impl Fn(&ClickEvent, &mut Window, &mut App) + 'static {
    let handler = std::rc::Rc::clone(handler);
    move |event, window, cx| {
        cx.stop_propagation();
        let selected = RowAction::Intent(Intent::SelectFile(entry.path.clone()));
        handler(selected, window, cx);
        let sent = command(&entry, event.click_count());
        handler(RowAction::Intent(Intent::Send(sent)), window, cx);
    }
}

fn matched_range(
    name: &str,
    look: &TreeLook,
) -> Option<(String, std::ops::Range<usize>)> {
    let query = look.query.as_deref()?;
    let range = highlight(name, query)?;
    Some((query.to_owned(), range))
}

fn command(
    entry: &FileTreeEntry,
    clicks: usize,
) -> Command {
    match entry.kind {
        FileKind::Directory(_) => Command::ToggleDirectory(entry.path.clone()),
        FileKind::File if clicks > 1 => Command::OpenFile(entry.path.clone()),
        FileKind::File | FileKind::Unreadable => Command::PreviewFile(entry.path.clone()),
    }
}

fn chevron(
    entry: &FileTreeEntry,
    palette: &Palette,
) -> Div {
    let turn = match entry.kind {
        FileKind::Directory(Expansion::Expanded) => std::f32::consts::FRAC_PI_2,
        FileKind::Directory(Expansion::Collapsed) | FileKind::File | FileKind::Unreadable => 0.0,
    };
    let caret = Icon::new(IconName::CaretRightBold)
        .size(ICON_TINY)
        .rotate(turn);
    let frame = div()
        .flex()
        .flex_none()
        .items_center()
        .justify_center()
        .size(ICON_MEDIUM)
        .text_color(palette.muted_foreground());
    match entry.kind {
        FileKind::Directory(_) => frame.child(caret),
        FileKind::File | FileKind::Unreadable => frame,
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::prelude::*;
    use gpui::point;
    use sidebar::{Expansion, FileKind};
    use slotview::{Badge, Tone};

    use crate::test_support::{measure, mount};

    fn entry(
        kind: FileKind,
        path: &str,
    ) -> FileTreeEntry {
        FileTreeEntry {
            path: path.into(),
            name: path.into(),
            depth: 0,
            kind,
            badges: Vec::new(),
            counts: None,
        }
    }

    #[gpui::test]
    fn a_row_is_twenty_six_pixels_tall(cx: &mut TestAppContext) {
        let bounds = measure(cx, |_, _| FileTreeRow {
            entry: entry(FileKind::File, "main.rs"),
            neighbours: (0, 0),
            input: None,
            selected: false,
            cut: false,
            note: None,
            target: None,
            look: TreeLook::default(),
            scope: std::rc::Rc::default(),
            handler: std::rc::Rc::new(|_, _, _| {}),
        });
        assert_eq!(f32::from(bounds.size.height), 26.0);
    }

    fn badge(
        text: Option<&str>,
        tone: Tone,
    ) -> Badge {
        Badge {
            icon: None,
            text: text.map(str::to_owned),
            tone,
            tooltip: None,
            lead: false,
            compact: false,
        }
    }

    #[gpui::test]
    fn the_badges_follow_the_name_in_one_group(cx: &mut TestAppContext) {
        let changed = FileTreeEntry {
            badges: vec![
                badge(Some("M"), Tone::Warning),
                badge(Some("+3"), Tone::Positive),
            ],
            ..entry(FileKind::File, "a.rs")
        };
        let cx = mount(cx, move |_, _| FileTreeRow {
            entry: changed.clone(),
            neighbours: (0, 0),
            input: None,
            selected: false,
            cut: false,
            note: None,
            target: None,
            look: TreeLook::default(),
            scope: std::rc::Rc::default(),
            handler: std::rc::Rc::new(|_, _, _| {}),
        });
        let group = cx.debug_bounds("row-badges").unwrap_or_default();
        let name = cx.debug_bounds("file-name").unwrap_or_default();
        assert_eq!(group.left() - name.right(), SPACE_SM);
    }

    #[test]
    fn a_directory_toggles_and_a_file_previews_on_a_click_and_opens_on_a_double_click() {
        assert_eq!(
            command(&entry(FileKind::Directory(Expansion::Collapsed), "src"), 1),
            Command::ToggleDirectory("src".into())
        );
        assert_eq!(
            command(&entry(FileKind::File, "a.rs"), 1),
            Command::PreviewFile("a.rs".into())
        );
        assert_eq!(
            command(&entry(FileKind::File, "a.rs"), 2),
            Command::OpenFile("a.rs".into())
        );
    }

    fn hovered_fill(
        cx: &mut TestAppContext,
        selection: ui::Pose,
    ) -> Option<gpui::Hsla> {
        let cx = mount(cx, move |_, _| FileTreeRow {
            entry: entry(FileKind::File, "main.rs"),
            neighbours: (0, 0),
            input: None,
            selected: selection == ui::Pose::On,
            cut: false,
            note: None,
            target: None,
            look: TreeLook::default(),
            scope: std::rc::Rc::default(),
            handler: std::rc::Rc::new(|_, _, _| {}),
        });
        let over = point(px(20.0), px(10.0));
        cx.simulate_mouse_move(over, None, gpui::Modifiers::none());
        cx.run_until_parked();
        cx.update(|window, _| {
            let quads = window.painted_quads().into_iter();
            let mut fills = quads.filter_map(|quad| quad.background.as_solid());
            fills.rfind(|fill| fill.a > 0.0)
        })
    }

    #[gpui::test]
    fn hover_washes_a_resting_row_and_leaves_a_selected_one_its_fill(cx: &mut TestAppContext) {
        let resting = hovered_fill(&mut *cx, ui::Pose::Off);
        let selected = hovered_fill(&mut *cx, ui::Pose::On);
        let palette = cx.update(|cx| Theme::app(cx).palette(Surface::Chrome));
        assert_eq!(resting, Some(palette.foreground().opacity(0.08)));
        assert_eq!(selected, Some(palette.sidebar_element_idle()));
    }
}
