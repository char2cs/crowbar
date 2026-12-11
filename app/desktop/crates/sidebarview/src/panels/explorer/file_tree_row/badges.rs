use gpui::{Div, InteractiveElement, ParentElement, Pixels, Styled, div, px};
use sidebar::GitStatus;
use slotview::Badges;
use ui::Palette;

use crate::sidebar::{SPACE_SM, SPACE_XS, TEXT_CAPTION};

const LETTER_SIZE: Pixels = px(10.0);
const LETTER_OPACITY: f32 = 0.8;

pub(crate) fn status_color(
    status: GitStatus,
    palette: &Palette,
) -> gpui::Hsla {
    match status {
        GitStatus::Added => palette.git_added(),
        GitStatus::Untracked => palette.git_untracked(),
        GitStatus::Modified => palette.git_modified(),
        GitStatus::StagedModified => palette.git_modified_staged(),
        GitStatus::Renamed => palette.git_renamed(),
        GitStatus::Deleted => palette.git_deleted(),
        GitStatus::Clean | GitStatus::Ignored => palette.foreground(),
    }
}

pub(crate) fn letter_badge(
    letter: char,
    mono: &'static str,
) -> Div {
    div()
        .flex_none()
        .debug_selector(|| "status-letter".into())
        .font_family(mono)
        .text_size(LETTER_SIZE)
        .line_height(LETTER_SIZE)
        .opacity(LETTER_OPACITY)
        .child(letter.to_string())
}

pub(crate) fn labelled(
    name: Div,
    letter: Option<Div>,
) -> Div {
    div()
        .flex()
        .flex_1()
        .min_w_0()
        .items_center()
        .gap(SPACE_SM)
        .child(name)
        .children(letter)
}

pub(crate) fn trailing(
    badges: &Badges<'_>,
    (mono, palette): (&'static str, &Palette),
) -> Option<Div> {
    let drawn = badges.trailing().any(|badge| badge.text.is_some());
    drawn.then(|| {
        badges
            .view(palette, mono)
            .debug_selector(|| "row-badges".into())
    })
}

pub(crate) fn counts_view(
    counts: (u32, u32),
    mono: &'static str,
    palette: &Palette,
) -> Div {
    let (added, deleted) = counts;
    div()
        .debug_selector(|| "row-counts".into())
        .flex()
        .flex_none()
        .gap(SPACE_XS)
        .font_family(mono)
        .text_size(TEXT_CAPTION)
        .children((added > 0).then(|| {
            div()
                .text_color(palette.sidebar_count_added())
                .child(format!("+{added}"))
        }))
        .children((deleted > 0).then(|| {
            div()
                .text_color(palette.sidebar_count_deleted())
                .child(format!("-{deleted}"))
        }))
}

#[cfg(test)]
mod tests {
    use slotview::{Badge, Tone};
    use ui::{Surface, Theme};

    use super::*;

    fn badge(text: Option<&str>) -> Badge {
        Badge {
            icon: None,
            text: text.map(str::to_owned),
            tone: Tone::Warning,
            tooltip: None,
            lead: false,
            compact: false,
        }
    }

    #[test]
    fn only_badges_with_text_open_a_group_after_the_name() {
        let theme = Theme::default();
        let palette = &theme.palette(Surface::Chrome);
        let cases = [
            ("none", vec![], false),
            ("text-less", vec![badge(None)], false),
            ("letter", vec![badge(Some("M"))], true),
            ("counts", vec![badge(Some("+3")), badge(Some("-1"))], true),
        ];
        for (name, all, drawn) in cases {
            let group = trailing(&Badges::new(&all), ("mono", palette));
            assert_eq!(group.is_some(), drawn, "{name}");
        }
    }

    #[test]
    fn a_modified_file_is_not_drawn_in_the_foreground_colour() {
        let theme = Theme::default();
        let palette = &theme.palette(Surface::Chrome);
        let modified = status_color(GitStatus::Modified, palette);
        assert_ne!(modified, status_color(GitStatus::Clean, palette));
    }
}
