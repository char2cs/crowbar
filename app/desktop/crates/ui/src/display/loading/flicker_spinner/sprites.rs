use std::collections::hash_map::RandomState;
use std::hash::BuildHasher as _;

use crate::display::loading::flicker_spinner::sprite::Sprite;

const SOURCES: &[&str] = &[
    include_str!("../../../../../../../panes/src/components/ui/spinner/spinners/bar-chart.svg"),
    include_str!("../../../../../../../panes/src/components/ui/spinner/spinners/bounce.svg"),
    include_str!("../../../../../../../panes/src/components/ui/spinner/spinners/busy.svg"),
    include_str!(
        "../../../../../../../panes/src/components/ui/spinner/spinners/classic-loading.svg"
    ),
    include_str!("../../../../../../../panes/src/components/ui/spinner/spinners/comet.svg"),
    include_str!("../../../../../../../panes/src/components/ui/spinner/spinners/dot-dot-dot.svg"),
    include_str!("../../../../../../../panes/src/components/ui/spinner/spinners/flash.svg"),
    include_str!(
        "../../../../../../../panes/src/components/ui/spinner/spinners/framer-loading.svg"
    ),
    include_str!("../../../../../../../panes/src/components/ui/spinner/spinners/galaxy.svg"),
    include_str!("../../../../../../../panes/src/components/ui/spinner/spinners/gradient.svg"),
    include_str!("../../../../../../../panes/src/components/ui/spinner/spinners/importing.svg"),
    include_str!("../../../../../../../panes/src/components/ui/spinner/spinners/infinite.svg"),
    include_str!("../../../../../../../panes/src/components/ui/spinner/spinners/initialising.svg"),
    include_str!("../../../../../../../panes/src/components/ui/spinner/spinners/loading-gifs.svg"),
    include_str!("../../../../../../../panes/src/components/ui/spinner/spinners/loading-graph.svg"),
    include_str!("../../../../../../../panes/src/components/ui/spinner/spinners/loading.svg"),
    include_str!("../../../../../../../panes/src/components/ui/spinner/spinners/newton.svg"),
    include_str!("../../../../../../../panes/src/components/ui/spinner/spinners/pacman.svg"),
    include_str!("../../../../../../../panes/src/components/ui/spinner/spinners/ripple.svg"),
    include_str!("../../../../../../../panes/src/components/ui/spinner/spinners/rocket.svg"),
    include_str!("../../../../../../../panes/src/components/ui/spinner/spinners/rolling-dice.svg"),
    include_str!("../../../../../../../panes/src/components/ui/spinner/spinners/saving.svg"),
    include_str!("../../../../../../../panes/src/components/ui/spinner/spinners/searching.svg"),
    include_str!("../../../../../../../panes/src/components/ui/spinner/spinners/sleepy.svg"),
    include_str!("../../../../../../../panes/src/components/ui/spinner/spinners/syncing.svg"),
    include_str!("../../../../../../../panes/src/components/ui/spinner/spinners/target.svg"),
    include_str!("../../../../../../../panes/src/components/ui/spinner/spinners/the-claw.svg"),
    include_str!(
        "../../../../../../../panes/src/components/ui/spinner/spinners/the-great-wave.svg"
    ),
    include_str!("../../../../../../../panes/src/components/ui/spinner/spinners/tiny-spinner.svg"),
    include_str!("../../../../../../../panes/src/components/ui/spinner/spinners/tumbleweed.svg"),
    include_str!("../../../../../../../panes/src/components/ui/spinner/spinners/unboxing.svg"),
];

pub(crate) fn pick() -> Option<Sprite> {
    let count = u64::try_from(SOURCES.len())
        .ok()
        .filter(|count| *count > 0)?;
    let roll = RandomState::new().hash_one(SOURCES.as_ptr()) % count;
    Sprite::parse(SOURCES.get(usize::try_from(roll).ok()?)?)
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use super::*;
    use crate::display::loading::flicker_spinner::spinner_clock::STEP;

    #[test]
    fn every_bundled_sprite_parses_and_steps_every_ninety_milliseconds() {
        for (index, source) in SOURCES.iter().enumerate() {
            let sprite = Sprite::parse(source).expect("bakes");
            assert_eq!(sprite.frame_at(Duration::ZERO).1, STEP, "sprite {index}");
        }
    }

    #[test]
    fn a_pick_bakes_one_of_the_sprites() {
        assert!(pick().is_some(), "a sprite");
    }
}
