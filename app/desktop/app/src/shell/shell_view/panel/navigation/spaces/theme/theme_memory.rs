use gradient::Conditions;
use themepicker::PickerMemory;
use ui::{FamilyNames, Theme};

use crate::shell::shell_view::panel::navigation::spaces::strip::followed::Followed;
use crate::shell::shell_view::panel::navigation::spaces::theme::theme_source::ThemeSource;
use crate::shell::shell_view::panel::navigation::spaces::theme::worn_tints::WornTints;

#[derive(Default)]
pub(crate) struct ThemeMemory {
    pub(super) applied: Option<(ThemeSource, Theme, Conditions)>,
    pub(super) picker: PickerMemory,
    pub(super) tints: WornTints,
    pub(crate) families: FamilyNames,
    pub(crate) followed: Followed,
    pub(crate) panel_space: Option<String>,
}

impl ThemeMemory {
    pub(super) fn is_sliding(&self) -> bool {
        self.applied
            .as_ref()
            .is_some_and(|(source, ..)| source.is_sliding())
    }
}

#[cfg(test)]
mod tests {
    use gradient::{Backing, Scheme};
    use sidebarview::SpaceBlend;

    use super::*;

    #[test]
    fn it_remembers_a_slide_until_something_still_is_applied() {
        let blend = SpaceBlend {
            from: "a".into(),
            to: "b".into(),
            progress: 0.5,
        };
        let mut memory = ThemeMemory::default();
        let conditions = Conditions::new(Scheme::Dark, Backing::Opaque);
        assert!(!memory.is_sliding(), "nothing yet");
        let ends = ["a", "b"].map(|space| store::StoredTheme::new(space.into(), None));
        let sliding = ThemeSource::Sliding(blend, ends);
        memory.applied = Some((sliding, Theme::default(), conditions));
        assert!(memory.is_sliding());
        let still = ThemeSource::Stored(None);
        memory.applied = Some((still, Theme::default(), conditions));
        assert!(!memory.is_sliding());
    }
}
