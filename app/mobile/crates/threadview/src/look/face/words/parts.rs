use sheet::{RunningFont, RunningPart, RunningTile, RunningTone, Symbol};
use slotview::Tone;
use ui::IconName;

pub(super) fn tile((icon, tone): (IconName, Tone)) -> RunningTile {
    RunningTile::Symbol {
        name: Symbol::of(icon),
        tone: told(tone),
    }
}

pub(super) fn said(
    text: String,
    tone: RunningTone,
) -> RunningPart {
    RunningPart {
        text,
        tone,
        font: RunningFont::Text,
    }
}

pub(super) fn small(
    text: String,
    tone: Tone,
) -> RunningPart {
    RunningPart {
        text,
        tone: told(tone),
        font: RunningFont::Mono,
    }
}

fn told(tone: Tone) -> RunningTone {
    match tone {
        Tone::Neutral => RunningTone::Neutral,
        Tone::Muted => RunningTone::Muted,
        Tone::Positive => RunningTone::Positive,
        Tone::Negative => RunningTone::Negative,
        Tone::Warning => RunningTone::Waiting,
        Tone::Accent => RunningTone::Accent,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn every_tone_of_a_row_has_its_own_on_the_card() {
        const CASES: [(Tone, RunningTone); 6] = [
            (Tone::Neutral, RunningTone::Neutral),
            (Tone::Muted, RunningTone::Muted),
            (Tone::Positive, RunningTone::Positive),
            (Tone::Negative, RunningTone::Negative),
            (Tone::Warning, RunningTone::Waiting),
            (Tone::Accent, RunningTone::Accent),
        ];
        for (tone, wanted) in CASES {
            assert_eq!(small("3".to_owned(), tone).tone, wanted);
        }
    }
}
