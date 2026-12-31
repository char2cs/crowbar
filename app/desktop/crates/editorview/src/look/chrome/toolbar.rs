use gpui::prelude::FluentBuilder as _;
use gpui::{
    AnyElement, App, FontWeight, Hsla, InteractiveElement as _, IntoElement as _,
    ParentElement as _, Pixels, StatefulInteractiveElement as _, Styled as _, Window, div, px,
};
use ui::{
    Icon, IconName, MaterialIcon, Palette, ProviderGlyph, ScaledText, Surface, Theme, radius,
    text_size,
};

use crate::look::chrome::caret::Caret;

use crate::document::Document;
use crate::document::document_opening::UNTITLED_SCHEME;
use crate::{NewFileName, Settings};

const SEPARATOR: char = '/';
const PATH: &str = "breadcrumb-path";
const FILE: &str = "breadcrumb-file";
const CHIPS: &str = "toolbar-chips";
const BAR_HEIGHT: f32 = 28.0;
const BAR_PADDING_X: f32 = 12.0;
const BAR_PADDING_Y: f32 = 4.0;
const LEFT_GAP: f32 = 8.0;
const RIGHT_GAP: f32 = 4.0;
const SEGMENT_GAP: f32 = 2.0;
const SEGMENT_HEIGHT: f32 = 32.0;
const SEGMENT_PADDING_X: f32 = 4.0;
const SEGMENT_PADDING_Y: f32 = 2.0;
const ICON_BOX: f32 = 20.0;
const ICON_SIZE: f32 = 16.0;
const CHEVRON_MARGIN_X: f32 = 2.0;
const CHIP_HEIGHT: f32 = 20.0;
const CHIP_PADDING_X: f32 = 6.0;
const CORNER: f32 = 4.0;
const DIVIDER_MARGIN_X: f32 = 4.0;
const DIVIDER_HEIGHT: f32 = 14.0;
const DIVIDER_ALPHA: f32 = 0.7;

pub(crate) struct Toolbar {
    path: String,
    language: editor::Language,
    notice: Option<&'static str>,
}

impl Toolbar {
    pub(crate) fn of(document: &Document) -> Self {
        let path = document.path();
        Self {
            path: path.to_owned(),
            language: editor::Language::of_path(path),
            notice: document.notice(),
        }
    }

    pub(crate) fn language(&self) -> editor::Language {
        self.language
    }

    pub(crate) fn previews(&self) -> bool {
        editor::Preview::of_path(&self.path).is_some()
    }

    pub(crate) fn has_rich_view(&self) -> bool {
        editor::Preview::has_rich_view(&self.path)
    }

    pub(crate) fn element(
        &self,
        caret: Caret,
        extras: (AnyElement, Option<AnyElement>),
        (window, cx): (&Window, &mut App),
    ) -> AnyElement {
        let (actions, after_language) = extras;
        let palette = Theme::of(window, cx).palette(Surface::Window);
        let divider = div()
            .mx(px(DIVIDER_MARGIN_X))
            .h(px(DIVIDER_HEIGHT))
            .w(px(1.0))
            .bg(palette.border().opacity(DIVIDER_ALPHA));
        let chips = div()
            .debug_selector(|| CHIPS.to_owned())
            .flex()
            .flex_none()
            .items_center()
            .gap(px(RIGHT_GAP))
            .child(actions)
            .child(divider)
            .child(
                chip(format!("{}:{}", caret.line, caret.column), &palette)
                    .text_size(ScaledText::Xs.size(&Theme::of(window, cx)))
                    .into_any_element(),
            )
            .child(
                chip(self.language.display_name().to_owned(), &palette)
                    .text_size(text_size::SM)
                    .font_weight(FontWeight::MEDIUM)
                    .into_any_element(),
            )
            .children(after_language);
        div()
            .flex()
            .flex_none()
            .min_h(px(BAR_HEIGHT))
            .items_center()
            .justify_between()
            .px(px(BAR_PADDING_X))
            .py(px(BAR_PADDING_Y))
            .child(self.breadcrumb(&palette, window, cx))
            .child(chips)
            .into_any_element()
    }

    fn breadcrumb(
        &self,
        palette: &Palette,
        window: &Window,
        cx: &mut App,
    ) -> AnyElement {
        let xs = ScaledText::Xs.size(&Theme::of(window, cx));
        let segments = segments(&self.path, Settings::of(cx).new_file_name);
        let file_name = segments.last().copied().unwrap_or(self.path.as_str());
        let icon = file_icon(file_name, palette, cx);
        let last = segments.len().saturating_sub(1);
        let drawn = segments.iter().enumerate().map(|(index, segment)| {
            div()
                .when(index == last, |d| d.debug_selector(|| FILE.to_owned()))
                .flex()
                .flex_none()
                .items_center()
                .gap(px(SEGMENT_GAP))
                .children((index > 0).then(|| chevron(xs, palette)))
                .child(segment_label((index, segment), last, palette))
        });
        div()
            .flex()
            .min_w_0()
            .items_center()
            .gap(px(LEFT_GAP))
            .text_size(xs)
            .child(
                div()
                    .id(PATH)
                    .debug_selector(|| PATH.to_owned())
                    .flex()
                    .min_w_0()
                    .overflow_x_scroll()
                    .items_center()
                    .gap(px(SEGMENT_GAP))
                    .child(icon)
                    .children(drawn),
            )
            .children(self.notice.map(|notice| chip(notice.to_owned(), palette)))
            .into_any_element()
    }
}

fn file_icon(
    file_name: &str,
    palette: &Palette,
    cx: &mut App,
) -> gpui::Div {
    let svg = MaterialIcon::of(file_name, cx).monochrome();
    div()
        .flex()
        .flex_none()
        .size(px(ICON_BOX))
        .items_center()
        .justify_center()
        .child(ProviderGlyph::new(svg, palette.muted_foreground()).size(px(ICON_SIZE)))
}

fn segments(
    path: &str,
    new_file: NewFileName,
) -> Vec<&str> {
    if new_file == NewFileName::Plain && path.starts_with(UNTITLED_SCHEME) {
        return vec![layout::UNTITLED];
    }
    path.split(SEPARATOR)
        .filter(|segment| !segment.is_empty())
        .collect()
}

fn chevron(
    size: Pixels,
    palette: &Palette,
) -> AnyElement {
    div()
        .mx(px(CHEVRON_MARGIN_X))
        .child(
            Icon::new(IconName::CaretRight)
                .size(size)
                .color(palette.muted_foreground()),
        )
        .into_any_element()
}

fn segment_label(
    (index, segment): (usize, &str),
    last: usize,
    palette: &Palette,
) -> AnyElement {
    div()
        .flex()
        .flex_none()
        .h(px(SEGMENT_HEIGHT))
        .items_center()
        .px(px(SEGMENT_PADDING_X))
        .py(px(SEGMENT_PADDING_Y))
        .rounded(px(CORNER))
        .text_size(text_size::SM)
        .font_weight(FontWeight::MEDIUM)
        .text_color(segment_ink((index, last), palette))
        .child(segment.to_owned())
        .into_any_element()
}

fn segment_ink(
    (index, last): (usize, usize),
    palette: &Palette,
) -> Hsla {
    if index == last {
        return palette.foreground();
    }
    palette.muted_foreground()
}

fn chip(
    text: String,
    palette: &Palette,
) -> gpui::Div {
    div()
        .flex()
        .h(px(CHIP_HEIGHT))
        .items_center()
        .px(px(CHIP_PADDING_X))
        .rounded(radius::MD)
        .text_color(palette.muted_foreground())
        .child(text)
}

#[cfg(test)]
mod tests {
    use gpui::{ScrollDelta, ScrollEvent, TestAppContext, point, size};

    use super::*;
    use crate::view::editor_view::test_support::opened_at;

    const LONG: &str = "/srv/projects/a-very-long-folder/spaces/alpha/another/note.txt";

    #[gpui::test]
    fn a_path_too_long_for_the_bar_scrolls_under_its_own_room_and_leaves_the_chips_theirs(
        cx: &mut TestAppContext
    ) {
        let (_, cx) = opened_at(LONG, cx);
        cx.simulate_resize(size(px(1600.0), px(400.0)));
        cx.run_until_parked();
        let wide = cx.debug_bounds(CHIPS).expect("chips");
        cx.simulate_resize(size(px(420.0), px(400.0)));
        cx.run_until_parked();
        let path = cx.debug_bounds(PATH).expect("path");
        let chips = cx.debug_bounds(CHIPS).expect("chips");
        assert_eq!(
            chips.size.width, wide.size.width,
            "the chips keep their room"
        );
        assert!(path.right() <= chips.left(), "{path:?} before {chips:?}");
        cx.simulate_event(ScrollEvent {
            position: path.center(),
            delta: ScrollDelta::Pixels(point(px(-2000.0), px(0.0))),
            ..ScrollEvent::default()
        });
        cx.run_until_parked();
        let file = cx.debug_bounds(FILE).expect("the file name");
        assert!(file.right() <= path.right(), "{file:?} within {path:?}");
    }

    #[test]
    fn a_path_shows_one_segment_per_folder_and_the_file_last() {
        let cases = [
            ("src/lib/main.rs", vec!["src", "lib", "main.rs"]),
            ("/etc/hosts", vec!["etc", "hosts"]),
            ("README.md", vec!["README.md"]),
            ("untitled:Untitled-1", vec!["untitled:Untitled-1"]),
        ];
        for (path, expected) in cases {
            assert_eq!(segments(path, NewFileName::Whole), expected, "{path}");
        }
        let plain = segments("untitled:Untitled-1", NewFileName::Plain);
        assert_eq!(plain, ["Untitled"], "on the phone");
    }
}
