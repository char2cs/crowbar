use gpui::{AnyElement, FontWeight, IntoElement, ParentElement, Pixels, Styled, div, rgb};
use sheet::{Color, RunningTile, RunningTone, Symbol};
use sidebar::Mark;
use ui::{Icon, IconName, Logo};

use crate::look::Look;

const CORNER: f32 = 0.28;
const LETTER: f32 = 0.56;
const EMOJI: f32 = 0.8;
const OPAQUE: u32 = 0xff;

pub(crate) fn tile(
    mark: &Mark,
    side: Pixels,
    look: &Look,
) -> AnyElement {
    let frame = div()
        .flex()
        .flex_none()
        .items_center()
        .justify_center()
        .size(side);
    let icon = |name| Icon::new(name).size(side).color(look.ink());
    match mark {
        Mark::Letter { letter, tint } => frame
            .rounded(side * CORNER)
            .bg(rgb(tint.rgb()))
            .text_size(side * LETTER)
            .line_height(side)
            .font_weight(FontWeight::SEMIBOLD)
            .text_color(look.palette.primary_foreground())
            .child(letter.to_string())
            .into_any_element(),
        Mark::Emoji(text) => frame
            .text_size(side * EMOJI)
            .line_height(side)
            .child(text.clone())
            .into_any_element(),
        Mark::Image(path) => frame
            .child(Logo::new(path).size(side).rounded(side * CORNER))
            .into_any_element(),
        Mark::Icon(name) => frame
            .child(icon(IconName::named(name).unwrap_or(IconName::Books)))
            .into_any_element(),
        Mark::Fallback => frame.child(icon(IconName::Books)).into_any_element(),
    }
}

pub(crate) fn told(mark: &Mark) -> RunningTile {
    let symbol = |icon| RunningTile::Symbol {
        name: Symbol::of(icon),
        tone: RunningTone::Neutral,
    };
    match mark {
        Mark::Letter { letter, tint } => RunningTile::Letter {
            letter: letter.to_string(),
            color: color(tint.rgb()),
        },
        Mark::Emoji(text) => RunningTile::Emoji { text: text.clone() },
        Mark::Image(path) => RunningTile::File {
            path: path.display().to_string(),
        },
        Mark::Icon(name) => symbol(IconName::named(name).unwrap_or(IconName::Books)),
        Mark::Fallback => symbol(IconName::Books),
    }
}

fn color(rgb: u32) -> Color {
    let gpui::Rgba { r, g, b, a } = gpui::rgba(rgb << u8::BITS | OPAQUE);
    Color {
        red: r,
        green: g,
        blue: b,
        alpha: a,
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::screen::Screen;
    use crate::test_support::shell::{Shell, project};

    #[gpui::test]
    fn a_space_is_drawn_whatever_its_mark_is(cx: &mut TestAppContext) {
        let marks = [
            Mark::Emoji("🚀".to_owned()),
            Mark::Icon("folder".to_owned()),
            Mark::Icon("no such icon".to_owned()),
            Mark::Fallback,
        ];
        let named = marks.into_iter().enumerate().map(|(at, mark)| {
            let mut space = project("here", &format!("s{at}"));
            space.mark = mark;
            (space, Vec::new())
        });
        let mut screen = Screen::open(cx, Shell::new(named.collect()));
        assert_eq!(screen.ids("space"), ["s0", "s1", "s2", "s3"]);
    }

    #[test]
    fn a_mark_is_told_as_what_it_is_drawn_from() {
        let books = || RunningTile::Symbol {
            name: Symbol::of(IconName::Books),
            tone: RunningTone::Neutral,
        };
        let cases = [
            (
                Mark::Emoji("🏹".to_owned()),
                RunningTile::Emoji {
                    text: "🏹".to_owned(),
                },
            ),
            (Mark::Icon("no such icon".to_owned()), books()),
            (Mark::Fallback, books()),
            (
                Mark::Image("/tmp/a.png".into()),
                RunningTile::File {
                    path: "/tmp/a.png".to_owned(),
                },
            ),
        ];
        for (mark, wanted) in cases {
            assert_eq!(told(&mark), wanted);
        }
        let red = color(0x00ff_0000);
        assert_eq!((red.red, red.green, red.alpha), (1.0, 0.0, 1.0));
    }
}
