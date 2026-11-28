use gradient::SpaceTheme;
use sidebarview::SpaceBlend;
use store::StoredTheme;

#[derive(Debug, Clone, PartialEq)]
pub(crate) enum ThemeSource {
    Held(SpaceTheme),
    Picked(SpaceTheme),
    Stored(Option<StoredTheme>),
    Sliding(SpaceBlend, [Option<StoredTheme>; 2]),
}

fn read(stored: Option<&StoredTheme>) -> SpaceTheme {
    stored.map_or_else(SpaceTheme::default, StoredTheme::read)
}

type End = Option<StoredTheme>;

fn oriented<'a>(
    active: Option<&str>,
    blend: &SpaceBlend,
    [from, to]: &'a [End; 2],
) -> (&'a End, &'a End, f32) {
    if active == Some(blend.to.as_str()) {
        return (to, from, blend.progress);
    }
    (from, to, 1.0 - blend.progress)
}

impl ThemeSource {
    pub(crate) fn theme(
        &self,
        active: Option<&str>,
    ) -> SpaceTheme {
        match self {
            Self::Held(theme) | Self::Picked(theme) => theme.clone(),
            Self::Stored(stored) => read(stored.as_ref()),
            Self::Sliding(blend, ends) => read(oriented(active, blend, ends).0.as_ref()),
        }
    }

    pub(crate) fn other(
        &self,
        active: Option<&str>,
    ) -> Option<(SpaceTheme, f32)> {
        let Self::Sliding(blend, ends) = self else {
            return None;
        };
        let (_, other, come) = oriented(active, blend, ends);
        Some((read(other.as_ref()), come))
    }

    pub(crate) fn blend(&self) -> Option<([SpaceTheme; 2], f32)> {
        let Self::Sliding(blend, ends) = self else {
            return None;
        };
        let ends = ends.each_ref().map(|end| read(end.as_ref()));
        Some((ends, blend.progress))
    }

    pub(crate) fn is_sliding(&self) -> bool {
        matches!(self, Self::Sliding(..))
    }

    pub(crate) fn is_held(&self) -> bool {
        matches!(self, Self::Held(_))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_a_held_theme_is_kept_from_web_panes() {
        let theme = SpaceTheme::default();
        let cases = [
            (ThemeSource::Held(theme.clone()), true),
            (ThemeSource::Picked(theme.clone()), false),
            (ThemeSource::Stored(None), false),
        ];
        for (source, held) in cases {
            assert_eq!(source.is_held(), held, "{source:?}");
            assert_eq!(source.theme(None), theme, "{source:?}");
            assert!(source.blend().is_none() && source.other(None).is_none());
        }
    }

    #[test]
    fn a_slide_wears_the_active_end_and_counts_progress_towards_it() {
        let blend = SpaceBlend {
            from: "a".into(),
            to: "b".into(),
            progress: 0.25,
        };
        let sliding = ThemeSource::Sliding(blend, [None, None]);
        for (active, come) in [("a", 0.75), ("b", 0.25)] {
            let (_, progress) = sliding.other(Some(active)).expect("sliding");
            assert!((progress - come).abs() < f32::EPSILON, "{active}");
        }
        assert!(sliding.is_sliding() && sliding.blend().is_some());
    }
}
