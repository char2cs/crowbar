use protocol::{Chip, Contribution, SlotTone};
use slotview::{Segment, Tone};
use store::extensions::ThreadSlots;

const OPENS: &str = "open";

#[must_use]
pub(crate) fn place(
    slots: Option<&ThreadSlots>,
    space: &str,
) -> Vec<Segment> {
    let chips = slots.into_iter().flat_map(|slots| &slots.chips.0);
    let segments = chips.flat_map(|chip| &chip.item.segments);
    let place: Vec<_> = segments
        .map(|segment| written(segment.text.as_str(), tone(segment.tone)))
        .collect();
    if place.is_empty() {
        return vec![written(space, Tone::Muted)];
    }
    place
}

#[must_use]
pub(crate) fn route(place: &[Segment]) -> String {
    let first = place.first();
    first.map_or_default(|segment| segment.text.clone())
}

#[must_use]
pub(crate) fn pressed(slots: &ThreadSlots) -> Option<&Contribution<Chip>> {
    let mut chips = slots.chips.0.iter();
    chips.find(|chip| chip.item.action.is_some())
}

#[must_use]
pub(crate) fn opens(chip: &Chip) -> &str {
    chip.tooltip.as_ref().map_or(OPENS, |said| said.as_str())
}

fn written(
    text: &str,
    tone: Tone,
) -> Segment {
    Segment {
        text: text.to_owned(),
        tone,
        mono: true,
    }
}

fn tone(tone: SlotTone) -> Tone {
    match tone {
        SlotTone::Neutral | SlotTone::Muted => Tone::Muted,
        SlotTone::Positive => Tone::Positive,
        SlotTone::Negative => Tone::Negative,
        SlotTone::Warning => Tone::Warning,
        SlotTone::Accent => Tone::Accent,
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::phone::shown::test_support::web::Web;

    const CHIPS: &str = r#"{"kind":"slot.thread-header.chips","items":[{"extensionId":"git","segments":[{"text":"crowbar/round","tone":"neutral"}]},{"extensionId":"git","segments":[{"text":"+34","tone":"positive"},{"text":"-2","tone":"negative"}],"tooltip":"review changes","action":"git.openReview"}]}"#;

    #[test]
    fn where_a_thread_works_stands_below_its_name() {
        let web = Web::default();
        web.give(CHIPS);
        let slots = web.slots.borrow().clone().expect("slots");
        for (slots, want) in [
            (None, vec![("Shop", Tone::Muted)]),
            (
                Some(&slots),
                vec![
                    ("crowbar/round", Tone::Muted),
                    ("+34", Tone::Positive),
                    ("-2", Tone::Negative),
                ],
            ),
        ] {
            let place = place(slots, "Shop");
            assert_eq!(route(&place), want[0].0);
            let told = place.iter().map(|part| (part.text.as_str(), part.tone));
            assert_eq!(told.collect::<Vec<_>>(), want);
        }
        let named = slots.chips.0.iter().map(|chip| opens(&chip.item));
        assert_eq!(named.collect::<Vec<_>>(), [OPENS, "review changes"]);
    }
}
