use std::time::{Duration, Instant};

use layout::Rect;
use ui::{Glide, Motion, SPRING};

const ENTER: Duration = Duration::from_millis(250);

#[derive(Debug, Clone, Copy, PartialEq, Default)]
pub(crate) enum CardEntrance {
    #[default]
    Unseen,
    Closed,
    Open(Glide),
}

impl CardEntrance {
    pub(crate) fn follow(
        self,
        card: Option<Rect>,
        (now, motion): (Instant, Motion),
    ) -> Self {
        match (self, card) {
            (_, None) => Self::Closed,
            (Self::Open(glide), Some(_)) => Self::Open(glide),
            (Self::Closed, Some(_)) => Self::Open(rising(now, motion)),
            (Self::Unseen, Some(_)) => Self::Open(arrived()),
        }
    }

    pub(crate) fn progress(
        self,
        now: Instant,
        motion: Motion,
    ) -> f32 {
        match self {
            Self::Open(glide) => glide.value(now, motion),
            Self::Unseen | Self::Closed => 1.0,
        }
    }

    pub(crate) fn is_running(
        self,
        now: Instant,
        motion: Motion,
    ) -> bool {
        matches!(self, Self::Open(glide) if glide.is_running(now, motion))
    }
}

fn arrived() -> Glide {
    Glide::resting(1.0, ENTER, SPRING)
}

fn rising(
    now: Instant,
    motion: Motion,
) -> Glide {
    if motion.is_reduced() {
        return arrived();
    }
    let mut glide = Glide::resting(0.0, ENTER, SPRING);
    glide.go_to(1.0, now, motion);
    glide
}

#[cfg(test)]
mod tests {
    use super::*;

    const CARD: Rect = Rect {
        x: 0.0,
        y: 0.0,
        width: 10.0,
        height: 10.0,
    };

    #[test]
    fn only_a_card_that_appears_after_the_pane_was_drawn_without_one_enters() {
        type Case = (&'static str, &'static [Option<Rect>], (f32, bool));
        const CASES: &[Case] = &[
            ("open at first sight", &[Some(CARD)], (1.0, false)),
            ("opened later", &[None, Some(CARD)], (0.0, true)),
            ("kept open", &[Some(CARD), Some(CARD)], (1.0, false)),
            ("closed again", &[None, Some(CARD), None], (1.0, false)),
        ];
        let (now, motion) = (Instant::now(), Motion::default());
        let followed =
            |entrance: CardEntrance, card: &Option<Rect>| entrance.follow(*card, (now, motion));
        for (name, cards, expected) in CASES {
            let entrance = cards.iter().fold(CardEntrance::default(), followed);
            let seen = (
                entrance.progress(now, motion),
                entrance.is_running(now, motion),
            );
            assert_eq!(seen, *expected, "{name}");
        }
    }
}
