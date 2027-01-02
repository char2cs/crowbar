use gpui::FontWeight;
use slotview::Badges;

use crate::look::Look;
use crate::look::face::fit::{Fit, SHELL_GAP};
use crate::look::face::seat::Seat;
use crate::look::face::{Face, GLYPH, MONO_DETAIL, SPINNER};

const SLACK: f32 = 1.0;
const LETTERS_THAT_PART: char = '\u{2e80}';

impl Face<'_> {
    pub(super) fn fit(
        &self,
        look: &Look,
        seat: Seat,
    ) -> Fit {
        let pictured = |size: f32| f32::from(look.picture(size)) + SHELL_GAP;
        let picture = self.glyph(look).map_or(0.0, |_| pictured(GLYPH));
        let spinner = self.is_busy().then(|| pictured(SPINNER));
        let others = spinner.unwrap_or_default() + self.badged(look) + seat.end;
        let word = look.is_huge().then(|| self.longest_word(look) + SLACK);
        Fit::of(
            seat.room,
            (picture, others),
            word.unwrap_or(f32::NEG_INFINITY),
        )
    }

    pub(super) fn name_font(
        &self,
        look: &Look,
    ) -> gpui::Font {
        gpui::Font {
            weight: FontWeight::MEDIUM,
            ..gpui::font(self.family(look).0)
        }
    }

    fn longest_word(
        &self,
        look: &Look,
    ) -> f32 {
        let font = self.name_font(look);
        let size = self.family(look).1;
        let label = self.row.shown_label();
        let words = words(label).into_iter();
        words
            .map(|word| look.width(word.trim_end(), font.clone(), size))
            .fold(0.0, f32::max)
    }

    fn badged(
        &self,
        look: &Look,
    ) -> f32 {
        let mono = gpui::font(look.mono);
        let badges = Badges::new(&self.row.badges);
        let texts = badges.trailing().filter_map(|badge| badge.text.clone());
        let wide = |text: String| look.width(&text, mono.clone(), MONO_DETAIL) + SHELL_GAP;
        texts.map(wide).sum()
    }
}

fn words(label: &str) -> Vec<&str> {
    let next = label.chars().skip(1).chain([' ']);
    let ends = label.char_indices().zip(next);
    let ends = ends.filter(|((_, letter), next)| parts_after(*letter, *next));
    let ends = ends.map(|((at, letter), _)| at + letter.len_utf8());
    let ends: Vec<usize> = ends.chain([label.len()]).collect();
    let starts = std::iter::once(0).chain(ends.iter().copied());
    let pieces = starts.zip(ends.iter().copied());
    pieces
        .filter_map(|(start, end)| label.get(start..end))
        .filter(|piece| !piece.is_empty())
        .collect()
}

fn parts_after(
    letter: char,
    next: char,
) -> bool {
    let joins = matches!(letter, '-' | '/') && !next.is_ascii_digit();
    letter.is_whitespace() || joins || letter >= LETTERS_THAT_PART
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_name_breaks_where_a_line_may_end() {
        let cases: [(&str, &[&str]); 4] = [
            ("the lighthouse", &["the ", "lighthouse"]),
            ("fix/lock-file", &["fix/", "lock-", "file"]),
            ("step-12", &["step-12"]),
            ("灯台", &["灯", "台"]),
        ];
        for (label, wanted) in cases {
            assert_eq!(words(label), wanted, "{label}");
        }
    }
}
