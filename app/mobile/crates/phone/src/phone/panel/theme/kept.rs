use std::rc::Rc;

use gradient::SpaceTheme;
use settings::{Backend, Key, LookChoice};
use sheet::Scheme;
use sidebar::{Command, ProjectId, Sink};
use store::StoredTheme;
use threadview::Source;
use ui::ThemeMode;

use crate::phone::panel::mode::{mode_of, scheme_of};

pub struct Kept {
    pub settings: Rc<dyn Backend>,
    pub places: Rc<dyn Source>,
    pub sink: Rc<dyn Sink>,
}

impl Kept {
    pub(super) fn theme(
        &self,
        space: &str,
    ) -> SpaceTheme {
        let space = ProjectId::from(space);
        let text = self.places.space_theme(&space);
        StoredTheme::new(space, text).read()
    }

    pub(super) fn keep_theme(
        &self,
        space: &str,
        theme: &SpaceTheme,
    ) -> Result<(), sidebar::Error> {
        let theme = store::theme_text(theme)?;
        let project = ProjectId::from(space);
        self.sink
            .dispatch(Command::SetSpaceTheme { project, theme })
    }

    pub(super) fn scheme(&self) -> Scheme {
        let look = LookChoice::read(&*self.settings);
        scheme_of(ThemeMode::named(look.mode.as_deref()))
    }

    pub(super) fn keep_scheme(
        &self,
        scheme: Scheme,
    ) -> Result<(), settings::Error> {
        let mode = mode_of(scheme).name();
        self.settings.set(&Key::new(LookChoice::MODE), mode.into())
    }
}

impl std::fmt::Debug for Kept {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("Kept")
            .field("scheme", &self.scheme())
            .finish_non_exhaustive()
    }
}

#[cfg(test)]
mod tests {
    use settings::{FakeBackend, Snapshot, Values};
    use sidebar::DemoShell;

    use super::*;
    use crate::phone::shown::test_support::desk::Desk;

    #[test]
    fn what_is_kept_is_read_again() {
        let desk = Rc::new(Desk::of(DemoShell::rich()));
        let kept = Kept {
            settings: Rc::new(FakeBackend::new(Snapshot::new(Values::default()))),
            places: Rc::clone(&desk) as _,
            sink: desk,
        };
        for scheme in [Scheme::Dark, Scheme::Light, Scheme::Auto] {
            kept.keep_scheme(scheme).unwrap();
            assert_eq!(kept.scheme(), scheme);
        }
        let mut theme = kept.theme("inv");
        theme.set_opacity(0.7);
        kept.keep_theme("inv", &theme).unwrap();
        assert_eq!(kept.theme("inv"), theme);
    }
}
