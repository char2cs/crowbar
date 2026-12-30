use sheet::{Answer, DeviceTrait};
use ui::{Appearance, Motion};

#[derive(Debug, Clone, Copy)]
pub struct Surroundings {
    pub system: Appearance,
    pub motion: Motion,
    pub text_scale: f32,
}

impl Surroundings {
    #[must_use]
    pub fn of(told: &Answer) -> Option<Self> {
        let Answer::Surroundings {
            dark,
            text_scale,
            traits,
            ..
        } = told
        else {
            return None;
        };
        let light = Self {
            system: Appearance::Light,
            motion: motion(traits),
            text_scale: *text_scale,
        };
        if !dark {
            return Some(light);
        }
        let system = Appearance::Dark;
        Some(Self { system, ..light })
    }
}

fn motion(traits: &[DeviceTrait]) -> Motion {
    if traits.contains(&DeviceTrait::ReducedMotion) {
        return Motion::reduced();
    }
    Motion::default()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn what_ios_says_of_the_device_becomes_what_the_app_wears() {
        for (dark, traits, system, is_reduced) in [
            ("true", "", Appearance::Dark, false),
            ("false", r#""boldText""#, Appearance::Light, false),
            ("false", r#""reducedMotion""#, Appearance::Light, true),
        ] {
            let edges = r#"{"top":0,"left":0,"bottom":0,"right":0}"#;
            let told = format!(
                r#"{{"kind":"surroundings","safeArea":{edges},"dark":{dark},"textScale":1.5,"traits":[{traits}]}}"#
            );
            let told = Answer::from_json(&told).unwrap();
            let found = Surroundings::of(&told).unwrap();
            let found = (found.system, found.motion.is_reduced(), found.text_scale);
            assert_eq!(found, (system, is_reduced, 1.5));
        }
        assert!(Surroundings::of(&Answer::Leave).is_none());
    }
}
