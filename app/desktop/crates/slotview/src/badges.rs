use crate::{Badge, Tone};

const IGNORED_OPACITY: f32 = 0.5;

pub(crate) fn is_marked(badge: &Badge) -> bool {
    badge.text.is_some() || badge.icon.is_some()
}

pub(crate) fn is_ignored(badge: &Badge) -> bool {
    !is_marked(badge) && badge.tone == Tone::Muted
}

#[derive(Clone, Copy, Debug)]
pub struct Badges<'a> {
    all: &'a [Badge],
}

impl<'a> Badges<'a> {
    pub fn new(all: &'a [Badge]) -> Self {
        Self { all }
    }

    pub fn lead(&self) -> Option<&'a Badge> {
        self.all.iter().find(|badge| badge.lead)
    }

    pub fn trailing(&self) -> impl Iterator<Item = &'a Badge> {
        self.all.iter().filter(|badge| !badge.lead)
    }

    pub fn is_compact(&self) -> bool {
        self.trailing().any(|badge| badge.compact)
    }

    pub fn opacity(&self) -> f32 {
        match self.all {
            [only] if is_ignored(only) => IGNORED_OPACITY,
            _ => 1.0,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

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

    fn led(badge: Badge) -> Badge {
        Badge {
            lead: true,
            ..badge
        }
    }

    fn tight(badge: Badge) -> Badge {
        Badge {
            compact: true,
            ..badge
        }
    }

    #[test]
    fn the_lead_badge_leaves_the_trailing_ones_after_the_label() {
        let all = [
            badge(Some("M"), Tone::Warning),
            led(badge(None, Tone::Warning)),
            badge(Some("+3"), Tone::Positive),
        ];
        let badges = Badges::new(&all);
        let trailing: Vec<_> = badges
            .trailing()
            .filter_map(|b| b.text.as_deref())
            .collect();
        assert_eq!(badges.lead().map(|b| b.lead), Some(true), "lead");
        assert_eq!(trailing, ["M", "+3"], "trailing keeps order");
        assert!(Badges::new(&all[..1]).lead().is_none(), "no lead");
    }

    #[test]
    fn compact_trailing_badges_are_reported() {
        let cases = [
            ("none", vec![], false),
            ("loose", vec![badge(Some("M"), Tone::Warning)], false),
            (
                "compact",
                vec![
                    tight(badge(Some("+2"), Tone::Positive)),
                    tight(badge(Some("-1"), Tone::Negative)),
                ],
                true,
            ),
            (
                "a compact lead does not count",
                vec![tight(led(badge(Some("L"), Tone::Muted)))],
                false,
            ),
        ];
        for (name, all, expected) in cases {
            assert_eq!(Badges::new(&all).is_compact(), expected, "{name}");
        }
    }

    #[test]
    fn only_a_lone_text_less_muted_badge_dims_the_row() {
        let ignored = badge(None, Tone::Muted);
        let cases = [
            ("ignored", vec![ignored.clone()], IGNORED_OPACITY),
            ("with text", vec![badge(Some("I"), Tone::Muted)], 1.0),
            ("other tone", vec![badge(None, Tone::Warning)], 1.0),
            (
                "not the only badge",
                vec![ignored, badge(Some("M"), Tone::Warning)],
                1.0,
            ),
            ("no badge", vec![], 1.0),
        ];
        for (name, all, expected) in cases {
            assert_eq!(Badges::new(&all).opacity(), expected, "{name}");
        }
    }
}
