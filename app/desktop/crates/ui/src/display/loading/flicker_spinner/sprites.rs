use std::collections::hash_map::RandomState;
use std::hash::{BuildHasher as _, DefaultHasher, Hash as _, Hasher as _};

use crate::display::loading::flicker_spinner::sprite::Sprite;

macro_rules! sprite {
    ($name:literal) => {
        (
            $name,
            include_str!(concat!(
                "../../../../../../../panes/src/components/ui/spinner/spinners/",
                $name,
                ".svg"
            )),
        )
    };
}

const SOURCES: &[(&str, &str)] = &[
    sprite!("bar-chart"),
    sprite!("bounce"),
    sprite!("busy"),
    sprite!("classic-loading"),
    sprite!("comet"),
    sprite!("dot-dot-dot"),
    sprite!("flash"),
    sprite!("framer-loading"),
    sprite!("galaxy"),
    sprite!("gradient"),
    sprite!("importing"),
    sprite!("infinite"),
    sprite!("initialising"),
    sprite!("loading-gifs"),
    sprite!("loading-graph"),
    sprite!("loading"),
    sprite!("newton"),
    sprite!("pacman"),
    sprite!("ripple"),
    sprite!("rocket"),
    sprite!("rolling-dice"),
    sprite!("saving"),
    sprite!("searching"),
    sprite!("sleepy"),
    sprite!("syncing"),
    sprite!("target"),
    sprite!("the-claw"),
    sprite!("the-great-wave"),
    sprite!("tiny-spinner"),
    sprite!("tumbleweed"),
    sprite!("unboxing"),
];

pub(crate) fn pick() -> Option<Sprite> {
    let roll = RandomState::new().hash_one(SOURCES.as_ptr());
    Sprite::parse(at(roll)?.1)
}

pub(crate) fn names() -> impl Iterator<Item = &'static str> {
    SOURCES.iter().map(|&(name, _)| name)
}

pub(crate) fn name_for(key: &str) -> &'static str {
    let mut hasher = DefaultHasher::new();
    key.hash(&mut hasher);
    at(hasher.finish()).map_or("", |&(name, _)| name)
}

pub(crate) fn named(name: &str) -> Option<Sprite> {
    let (_, source) = SOURCES.iter().find(|(held, _)| *held == name)?;
    Sprite::parse(source)
}

fn at(roll: u64) -> Option<&'static (&'static str, &'static str)> {
    let count = u64::try_from(SOURCES.len())
        .ok()
        .filter(|count| *count > 0)?;
    SOURCES.get(usize::try_from(roll % count).ok()?)
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use super::*;
    use crate::display::loading::flicker_spinner::spinner_clock::STEP;

    #[test]
    fn every_bundled_sprite_parses_and_steps_every_ninety_milliseconds() {
        for (index, (_, source)) in SOURCES.iter().enumerate() {
            let sprite = Sprite::parse(source).expect("bakes");
            assert_eq!(sprite.frame_at(Duration::ZERO).1, STEP, "sprite {index}");
        }
    }

    #[test]
    fn a_key_always_has_the_same_sprite_and_keys_have_many() {
        let picked: Vec<_> = (0..200).map(|at| name_for(&format!("row {at}"))).collect();
        let again: Vec<_> = (0..200).map(|at| name_for(&format!("row {at}"))).collect();
        assert_eq!(picked, again);
        let different: std::collections::BTreeSet<_> = picked.iter().collect();
        assert!(different.len() > 20, "{different:?}");
        assert!(names().all(|name| named(name).is_some()));
        assert!(named("no such sprite").is_none());
        assert!(pick().is_some(), "a sprite");
    }
}
