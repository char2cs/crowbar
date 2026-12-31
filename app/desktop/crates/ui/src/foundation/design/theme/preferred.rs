use crate::foundation::design::scale::single_precision;
use crate::foundation::design::theme::{Theme, ThemeMode};
use crate::foundation::design::tokens::text::family_names::FamilyNames;
use crate::foundation::design::tokens::text::font::{
    HEADING_FAMILY, MONO_FAMILY, UI_FAMILY, registered_family,
};

const FAMILIES: usize = 3;

#[derive(Debug, Clone, Copy, PartialEq, Default)]
pub struct Preferred<'a> {
    pub mode: Option<&'a str>,
    pub size: Option<f64>,
    pub families: [Option<&'a str>; FAMILIES],
}

impl Theme {
    #[must_use]
    pub fn preferring(
        self,
        preferred: Preferred<'_>,
        names: &mut FamilyNames,
    ) -> Self {
        let themed = self.with_mode(ThemeMode::named(preferred.mode));
        let sized = preferred.size.map_or(themed, |points| {
            themed.with_ui_font_size(single_precision(points))
        });
        let mut named = |name: Option<&str>, own: &'static str| {
            name.and_then(|name| names.intern(registered_family(name), own))
        };
        let [ui, heading, mono] = preferred.families;
        let ui = named(ui, UI_FAMILY);
        let heading = named(heading, HEADING_FAMILY);
        let mono = named(mono, MONO_FAMILY);
        let faced = ui.map_or(sized, |family| sized.with_ui_family(family));
        let headed = heading.map_or(faced, |family| faced.with_heading_family(family));
        mono.map_or(headed, |family| headed.with_mono_family(family))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn stored_values_pick_the_mode_and_scale_and_unset_ones_keep_the_defaults() {
        let base = Theme::default();
        let mut names = FamilyNames::default();
        let preferred = Preferred {
            mode: Some("dark"),
            size: Some(30.0),
            families: [Some("Inter"), Some("Lora"), Some("Fira Code")],
        };
        let set = base.preferring(preferred, &mut names);
        assert_eq!(
            (set.ui_family(), set.heading_family(), set.mono_family()),
            ("Inter", "Lora", "Fira Code")
        );
        assert_eq!(set.mode(), ThemeMode::Dark);
        assert!(set.ui_scale() > base.ui_scale());
        let unset = base.preferring(Preferred::default(), &mut names);
        assert_eq!(
            (unset.ui_family(), unset.heading_family()),
            (base.ui_family(), base.heading_family())
        );
        assert_eq!(unset.mode(), ThemeMode::System);
    }

    #[test]
    fn a_stored_web_family_name_draws_with_the_bundled_face() {
        let preferred = Preferred {
            families: [Some("CalSansUI"), None, Some("Geist Mono Variable")],
            ..Preferred::default()
        };
        let set = Theme::default().preferring(preferred, &mut FamilyNames::default());
        assert_eq!(
            (set.ui_family(), set.mono_family()),
            (UI_FAMILY, MONO_FAMILY)
        );
    }
}
