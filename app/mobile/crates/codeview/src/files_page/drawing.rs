use gpui::prelude::FluentBuilder as _;
use gpui::{
    AnyElement, App, ClickEvent, Context, Div, Entity, InteractiveElement as _, IntoElement as _,
    ParentElement as _, SharedString, StatefulInteractiveElement as _, Styled as _, Window, div,
    px,
};
use ideshell::FileGlyph;
use ideshell::tone_color;
use sidebar::{Expansion, FileDrop, FileKind, FileRow, FileTreeView};
use slotview::Badges;
use ui::{
    ClickTarget as _, FittedText, Icon, IconName, MaterialTable, Palette, PartState, ReadPart,
    Readable as _, Surface, Theme, text_size, touch_wash,
};

use crate::files_page::framing::framing;
use crate::look::frame::Frames;
use crate::look::glyph::of_file;
use crate::workspace::Workspace;
use crate::workspace::file::offering::row_id;

pub(super) const ROW_TEXT: f32 = 16.0;
const ROW_LINE: f32 = 20.0;
const BADGE: f32 = 12.0;
const PICTURE: f32 = 20.0;
const TURN: f32 = 12.0;
const GAP: f32 = 8.0;
const EDGE: f32 = 12.0;
const LIFTED: f32 = 0.4;
const UNREADABLE: &str = "Can't be read";
const FOLDER: &str = "Folder";
const LETTERS: &str = "file letters";

pub(super) struct Drawing {
    pub(super) workspace: Entity<Workspace>,
    pub(super) view: FileTreeView,
    pub(super) frames: Frames,
    pub(super) carried: Option<String>,
    pub(super) target: Option<FileDrop>,
}

impl Drawing {
    pub(super) fn row(
        &self,
        (row, height): (&FileRow, f32),
        window: &Window,
        cx: &mut App,
    ) -> AnyElement {
        let theme = Theme::of(window, cx);
        let palette = theme.palette(Surface::Ground);
        let id: SharedString = row_id(&row.path).into();
        let icons = cx.default_global::<MaterialTable>();
        let glyph = FileGlyph::of((self.view.icons, row.kind), &row.name, icons);
        let badges = Badges::new(&row.badges);
        let press = self.press(row);
        let letters_of_a_row = (ROW_TEXT, ROW_LINE);
        let name = FittedText::line(name_of(row), letters_of_a_row, (height, theme.ui_scale()));
        let target = self.target.as_ref();
        let is_target = target.is_some_and(|target| target.marks(&row.path));
        div()
            .id(id.clone())
            .relative()
            .flex()
            .items_center()
            .gap(px(GAP))
            .w_full()
            .h(px(height))
            .pl(px(EDGE + f32::from(row.depth) * self.view.indent))
            .pr(px(EDGE))
            .text_size(text_size::of(ROW_TEXT))
            .text_color(palette.foreground())
            .opacity(badges.opacity())
            .when(self.carried.as_deref() == Some(&row.path), |it| {
                it.opacity(LIFTED)
            })
            .when(is_target, |it| it.bg(palette.sidebar_drop_nest()))
            .click_target()
            .child(touch_wash(palette.accent(), px(0.0)))
            .child(framing((&row.path, row.kind), &self.frames))
            .child(turn(row.kind, &palette))
            .child(of_file(glyph, px(PICTURE), palette.muted_foreground()))
            .child(name)
            .child(letters(&badges, window, cx))
            .readable(told_of(row, id))
            .on_click(press)
            .into_any_element()
    }

    fn press(
        &self,
        row: &FileRow,
    ) -> impl Fn(&ClickEvent, &mut Window, &mut App) + 'static {
        let (workspace, path, kind) = (self.workspace.clone(), row.path.clone(), row.kind);
        move |_, _, cx| {
            workspace.update(cx, |workspace, cx| pressed(workspace, (&path, kind), cx));
        }
    }
}

fn letters(
    badges: &Badges<'_>,
    window: &Window,
    cx: &App,
) -> Div {
    let theme = Theme::of(window, cx);
    let palette = theme.palette(Surface::Ground);
    let told = badges.trailing().filter_map(|badge| {
        let ink = tone_color(badge.tone, &palette);
        Some(div().text_color(ink).child(badge.text.clone()?))
    });
    div()
        .debug_selector(|| LETTERS.into())
        .flex()
        .flex_none()
        .font_family(theme.mono_family())
        .text_size(text_size::of(BADGE))
        .children(told)
}

fn pressed(
    workspace: &mut Workspace,
    (path, kind): (&str, FileKind),
    cx: &mut Context<'_, Workspace>,
) {
    match kind {
        FileKind::File => workspace.open_file(path, cx),
        FileKind::Directory(_) => workspace.toggle_folder(path, cx),
        FileKind::Unreadable => {},
    }
}

fn turn(
    kind: FileKind,
    palette: &Palette,
) -> Div {
    let icon = match kind {
        FileKind::Directory(Expansion::Expanded) => Some(IconName::CaretDown),
        FileKind::Directory(Expansion::Collapsed) => Some(IconName::CaretRight),
        FileKind::File | FileKind::Unreadable => None,
    };
    let ink = palette.muted_foreground();
    div()
        .flex_none()
        .size(px(TURN))
        .when_some(icon, |it, icon| {
            it.child(Icon::new(icon).size(px(TURN)).color(ink))
        })
}

fn name_of(row: &FileRow) -> SharedString {
    match row.kind {
        FileKind::Unreadable => UNREADABLE.into(),
        FileKind::File | FileKind::Directory(_) => row.name.clone().into(),
    }
}

fn told_of(
    row: &FileRow,
    id: SharedString,
) -> ReadPart {
    let part = ReadPart::button(id, words_of(row));
    let (value, state) = match row.kind {
        FileKind::Directory(Expansion::Expanded) => (Some(FOLDER), Some(PartState::Expanded)),
        FileKind::Directory(Expansion::Collapsed) => (Some(FOLDER), Some(PartState::Collapsed)),
        FileKind::Unreadable => (Some(UNREADABLE), Some(PartState::Disabled)),
        FileKind::File => (None, None),
    };
    part.valued(value).in_state(state)
}

fn words_of(row: &FileRow) -> SharedString {
    let badges = Badges::new(&row.badges);
    let told = badges.trailing().filter_map(|badge| badge.text.as_deref());
    let words = std::iter::once(row.name.as_str()).chain(told);
    words.collect::<Vec<_>>().join(", ").into()
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use sidebar::FileKind;
    use ui::PartState;

    use super::{EDGE, LETTERS};
    use crate::test_support::folder::{file, some_files};
    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_folder_opens_its_files_where_it_stands(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.turn_to_files();
        assert_eq!(screen.files(), ["src", "src/lib.rs", "README.md"]);
        screen.press("file src");
        assert_eq!(screen.files(), ["src", "README.md"]);
        screen.press("file src");
        assert_eq!(screen.files(), ["src", "src/lib.rs", "README.md"]);
        let inner = screen.frame_of("file src/lib.rs");
        assert!(inner.height >= 44.0, "{inner:?}");
        assert_eq!(screen.words_of("file src/lib.rs"), "lib.rs, M");
    }

    #[gpui::test]
    fn the_files_stand_apart_however_large_the_text_is(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.turn_to_files();
        for (scale, height) in [(1.0, 44.0), (3.0, 78.0)] {
            screen.scale_text(scale);
            let folder = screen.frame_of("file src");
            let inner = screen.frame_of("file src/lib.rs");
            assert!(
                (folder.height - height).abs() < 1.0,
                "at {scale}: {folder:?}"
            );
            assert!(folder.y + folder.height <= inner.y + 0.5, "at {scale}");
        }
    }

    #[gpui::test]
    fn a_tap_at_either_edge_of_a_row_is_a_tap_on_it(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.turn_to_files();
        let page = screen.frame_of("files heading").width;
        for (across, shown) in [(page - EDGE / 2.0, 2), (EDGE / 2.0, 3)] {
            let row = screen.frame_of("file src");
            assert_eq!((row.x, row.width), (0.0, page), "what is read is the row");
            screen.tap((across, row.y + 1.0));
            assert_eq!(screen.files().len(), shown, "the folder at {across}");
        }
        screen.press("filter");
        screen.keys("l i b");
        let row = screen.frame_of("file src/lib.rs");
        screen.tap((page - EDGE / 2.0, row.y + row.height - 1.0));
        assert_eq!(screen.turned(), Some(stage::Page::Code));
    }

    #[gpui::test]
    fn the_letter_of_a_file_follows_its_name(cx: &mut TestAppContext) {
        let changed = some_files().remove(1);
        let mut screen = Screen::with_files(cx, vec![changed]);
        screen.turn_to_files();
        let letters = screen.cx.debug_bounds(LETTERS).unwrap();
        assert!(letters.left() < px(200.0), "{letters:?}");
    }

    #[gpui::test]
    fn the_letters_of_a_file_stand_whole_on_the_page(cx: &mut TestAppContext) {
        let mut row = some_files().remove(1);
        row.name = "a-file-with-quite-a-long-name.md".to_owned();
        let mut screen = Screen::with_files(cx, vec![row]);
        screen.turn_to_files();
        let page = screen.frame_of("files heading").width;
        for scale in [1.0, 2.0, 3.0] {
            screen.scale_text(scale);
            let letters = screen.cx.debug_bounds(LETTERS).unwrap();
            assert!(letters.size.width > px(0.0), "at {scale}");
            assert!(
                letters.right() <= px(page - EDGE),
                "at {scale}: {letters:?}"
            );
        }
    }

    #[gpui::test]
    fn a_folder_is_read_as_one_and_tells_whether_it_is_open(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.turn_to_files();
        for (id, value, states) in [
            ("file src", Some("Folder"), vec![PartState::Expanded]),
            ("file README.md", None, Vec::new()),
        ] {
            let part = screen.part(id);
            assert_eq!(
                (part.value.as_deref(), part.states),
                (value, states),
                "{id}"
            );
        }
        screen.press("file src");
        assert_eq!(screen.part("file src").states, [PartState::Collapsed]);
    }

    #[gpui::test]
    fn what_cannot_be_read_is_told_as_unavailable(cx: &mut TestAppContext) {
        let mut screen = Screen::with_files(cx, vec![file("locked", FileKind::Unreadable)]);
        screen.turn_to_files();
        let part = screen.part("file locked");
        assert_eq!(part.value.as_deref(), Some("Can't be read"));
        assert_eq!(part.states, [PartState::Disabled]);
    }

    #[gpui::test]
    fn a_long_name_is_fitted_into_its_row_at_every_accessibility_size(cx: &mut TestAppContext) {
        const NAME: &str = "round_prices_to_cents.rs";
        let row = file(NAME, FileKind::File);
        let mut screen = Screen::with_files(cx, vec![row]);
        screen.turn_to_files();
        for size in [28.0, 33.0, 40.0, 47.0, 53.0] {
            screen.scale_text(size / 17.0);
            let row = screen.frame_of(&format!("file {NAME}"));
            let name = screen.cx.debug_bounds("fitted round_prices_to_cents.rs");
            let name = name.expect("the name");
            let (right, bottom) = (f32::from(name.right()), f32::from(name.bottom()));
            assert!(right <= row.x + row.width, "{size}: {name:?}");
            assert!(bottom <= row.y + row.height, "{size}: {name:?}");
        }
    }
}
