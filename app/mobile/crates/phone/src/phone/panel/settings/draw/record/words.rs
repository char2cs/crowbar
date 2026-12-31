use base64::Engine as _;
use base64::prelude::BASE64_STANDARD as STANDARD;
use settings::{Line, Record};
use sheet::{Icon, Tone};
use ui::png_of;

use crate::phone::panel::settings::draw::drawing::Drawing;
use crate::phone::panel::settings::draw::piece::glyph;

const LINE: &str = "\n";
const PICTURE: u16 = 72;
const TAG: &str = " \u{b7} ";

pub(in crate::phone::panel::settings::draw) fn words(record: &Record) -> (Option<String>, Tone) {
    let tags = record.tags().join(TAG);
    let tags = Some(tags).filter(|tags| !tags.is_empty());
    let waiting = record.offered_actions().iter();
    let waiting = waiting.filter_map(settings::RecordAction::disabled_reason);
    let lines: Vec<String> = record
        .lines()
        .iter()
        .map(Line::told)
        .chain(tags)
        .chain(waiting.map(str::to_owned))
        .collect();
    let mut tones = record.lines().iter().map(Line::tone);
    let loud = tones.find(|tone| *tone != settings::Tone::Neutral);
    let loud = loud.or_else(|| record.status_tone());
    let detail = (!lines.is_empty()).then(|| lines.join(LINE));
    (detail, loud.map_or(Tone::Neutral, tone_of))
}

pub(in crate::phone::panel::settings::draw) fn tone_of(tone: settings::Tone) -> Tone {
    match tone {
        settings::Tone::Neutral => Tone::Neutral,
        settings::Tone::Success => Tone::Success,
        settings::Tone::Warning => Tone::Warning,
        settings::Tone::Error => Tone::Error,
        settings::Tone::Pending => Tone::Pending,
    }
}

pub(in crate::phone::panel::settings::draw) fn icon(
    drawing: &Drawing<'_>,
    record: &Record,
) -> Option<Icon> {
    let picture = record.artwork_svg();
    let picture = picture.and_then(|svg| png_of(svg, PICTURE, &drawing.source.renderer));
    let picture = picture.map(|file| Icon::Picture {
        data: STANDARD.encode(file),
    });
    picture.or_else(|| record.icon_stem().and_then(glyph))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_record_says_all_its_lines_in_the_loudest_tone() {
        let warned = Line::plain("Not signed in").toned(settings::Tone::Warning);
        let cases = [
            (Record::new("a", "A"), (None, Tone::Neutral)),
            (
                Record::new("a", "A").status(settings::Tone::Success),
                (None, Tone::Success),
            ),
            (
                Record::new("a", "A")
                    .status(settings::Tone::Success)
                    .line(Line::plain("1.0"))
                    .line(warned)
                    .tag("custom"),
                (Some("1.0\nNot signed in\ncustom"), Tone::Warning),
            ),
        ];
        for (record, (detail, tone)) in cases {
            assert_eq!(words(&record), (detail.map(str::to_owned), tone));
        }
    }
}
