use sheet::{Color, RunningTile, RunningTone, Symbol};
use sidebar::Mark;
use ui::IconName;

const OPAQUE: u32 = 0xff;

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
    use super::*;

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
