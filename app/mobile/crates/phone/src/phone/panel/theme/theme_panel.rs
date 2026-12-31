use std::rc::Rc;

use gradient::{Backing, SpaceTheme};
use settings::{Backend, Error, Key, LookChoice};
use sheet::{Answer, Request, Scheme, Sheet, Theme};
use ui::ThemeMode;

use crate::phone::panel::mode::{mode_of, scheme_of};
use crate::phone::panel::theme::picker::Picker;
use crate::phone::panel::theme::picture;
use crate::phone::panel::theme::theme_event::ThemeEvent;
use crate::phone::panel::theme::theme_opening::ThemeOpening;
use crate::phone::swift::said::problem::problem;
use crate::phone::swift::voice::Voice;

const SHEET: &str = "theme";
const NOT_SAVED: &str = "The theme was not saved";

pub struct ThemePanel {
    settings: Rc<dyn Backend>,
    voice: Rc<dyn Voice>,
    opened: Option<(ThemeOpening, Picker)>,
    shown: Option<Theme>,
}

impl ThemePanel {
    #[must_use]
    pub fn new(
        settings: Rc<dyn Backend>,
        voice: Rc<dyn Voice>,
    ) -> Self {
        Self {
            settings,
            voice,
            opened: None,
            shown: None,
        }
    }

    pub fn open(
        &mut self,
        opening: ThemeOpening,
    ) {
        let theme = self.stored(&opening.space);
        let picker = Picker::new(theme, opening.backing);
        let drawn = picture::theme(&picker, (&opening.title, self.scheme()));
        self.voice.say(&Request::Show {
            id: SHEET.to_owned(),
            sheet: Sheet::Theme(drawn.clone()),
        });
        self.opened = Some((opening, picker));
        self.shown = Some(drawn);
    }

    #[must_use]
    pub fn worn(
        &self,
        space: &str,
    ) -> Option<&SpaceTheme> {
        let (opening, picker) = self.opened.as_ref()?;
        (opening.space == space).then(|| picker.edit.theme())
    }

    pub fn hear(
        &mut self,
        answer: &Answer,
    ) -> Option<ThemeEvent> {
        let (opening, picker) = self.opened.as_mut()?;
        let is_other = matches!(answer, Answer::Closed { id } if id != SHEET);
        if is_other {
            return None;
        }
        let before = picker.edit.theme().clone();
        let unsaved = picker.hear(answer);
        let after = picker.edit.theme().clone();
        let space = opening.space.clone();
        if let Some(theme) = unsaved {
            self.tell(store::save_space_theme(&*self.settings, &space, &theme));
        }
        if matches!(answer, Answer::Closed { .. }) {
            self.opened = None;
            return Some(ThemeEvent::Closed);
        }
        if let Answer::PickScheme { scheme } = answer {
            self.pick(*scheme);
        }
        self.show();
        (before != after).then_some(ThemeEvent::Worn(after))
    }

    pub fn follow(
        &mut self,
        backing: Backing,
    ) {
        let Some((opening, _)) = self.opened.as_ref() else {
            return;
        };
        let theme = self.stored(&opening.space);
        if let Some((_, picker)) = self.opened.as_mut() {
            picker.follow(theme, backing);
        }
        self.show();
    }

    fn stored(
        &self,
        space: &str,
    ) -> SpaceTheme {
        store::space_theme(&*self.settings, space)
    }

    fn scheme(&self) -> Scheme {
        let look = LookChoice::read(&*self.settings);
        scheme_of(ThemeMode::named(look.mode.as_deref()))
    }

    fn pick(
        &self,
        scheme: Scheme,
    ) {
        let mode = mode_of(scheme).name();
        self.tell(self.settings.set(&Key::new(LookChoice::MODE), mode.into()));
    }

    fn tell(
        &self,
        done: Result<(), Error>,
    ) {
        if let Err(error) = done {
            self.voice.say(&problem((NOT_SAVED, &error.to_string())));
        }
    }

    fn show(&mut self) {
        let Some((opening, picker)) = &self.opened else {
            return;
        };
        let drawn = picture::theme(picker, (&opening.title, self.scheme()));
        if self.shown.as_ref() == Some(&drawn) {
            return;
        }
        self.voice.say(&Request::Change {
            id: SHEET.to_owned(),
            sheet: Sheet::Theme(drawn.clone()),
        });
        self.shown = Some(drawn);
    }
}

impl std::fmt::Debug for ThemePanel {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("ThemePanel")
            .field("opened", &self.opened)
            .finish_non_exhaustive()
    }
}

#[cfg(test)]
mod tests {
    use settings::{FakeBackend, Follow as _, Read as _, Snapshot, Values};
    use sheet::{Phase, Point, ThemeStep};

    use super::*;
    use crate::phone::shown::test_support::spoken::Spoken;

    const SPACE: &str = "inv";

    struct Studio {
        backend: FakeBackend,
        spoken: Rc<Spoken>,
        panel: ThemePanel,
    }

    fn studio() -> Studio {
        let backend = FakeBackend::new(Snapshot::new(Values::default()));
        let spoken = Rc::new(Spoken::default());
        let mut panel = ThemePanel::new(Rc::new(backend.clone()), Rc::clone(&spoken) as _);
        panel.open(ThemeOpening {
            space: SPACE.into(),
            title: "Inventory".into(),
            backing: Backing::Opaque,
        });
        Studio {
            backend,
            spoken,
            panel,
        }
    }

    impl Studio {
        fn shown(&self) -> Theme {
            let theme = self.spoken.last(|said| match said {
                Request::Show { sheet, .. } | Request::Change { sheet, .. } => Some(sheet.clone()),
                _ => None,
            });
            match theme {
                Some(Sheet::Theme(theme)) => theme,
                other => panic!("the theme sheet, not {other:?}"),
            }
        }
    }

    fn dot(phase: Phase) -> Answer {
        let at = match phase {
            Phase::Began => Point { x: 0.4, y: 0.4 },
            _ => Point { x: 0.6, y: 0.3 },
        };
        Answer::MoveDot { dot: 0, at, phase }
    }

    fn strength(phase: Phase) -> Answer {
        let strength = 0.7;
        Answer::SetStrength { strength, phase }
    }

    fn depth(phase: Phase) -> Answer {
        Answer::SetDepth { depth: 3.0, phase }
    }

    fn saves(studio: &Studio) -> (Rc<std::cell::Cell<usize>>, settings::Subscription) {
        let saved = Rc::<std::cell::Cell<usize>>::default();
        let count = Rc::clone(&saved);
        let listener = Rc::new(move |_: &settings::Change| count.update(|count| count + 1));
        (saved, studio.backend.subscribe(listener))
    }

    #[test]
    fn what_a_finger_drags_is_worn_at_once_and_saved_once() {
        for drag in [dot, strength, depth] {
            let mut studio = studio();
            let (saved, _counted) = saves(&studio);
            studio.panel.hear(&drag(Phase::Began));
            studio.panel.hear(&drag(Phase::Moved));
            let worn = studio.panel.worn(SPACE).cloned();
            assert_ne!(worn, Some(store::space_theme(&studio.backend, SPACE)));
            assert_eq!(saved.get(), 0);
            studio.panel.follow(Backing::Opaque);
            studio.panel.hear(&drag(Phase::Ended));
            assert_eq!(saved.get(), 1);
            let worn = studio.panel.worn(SPACE).cloned();
            assert_eq!(worn, Some(store::space_theme(&studio.backend, SPACE)));
            let id = SHEET.to_owned();
            assert_eq!(
                studio.panel.hear(&Answer::Closed { id }),
                Some(ThemeEvent::Closed)
            );
            assert_eq!(saved.get(), 1);
        }
    }

    #[test]
    fn a_sheet_closed_under_the_finger_saves_what_was_worn() {
        let mut studio = studio();
        let (saved, _counted) = saves(&studio);
        studio.panel.hear(&dot(Phase::Began));
        let worn = studio.panel.worn(SPACE).cloned();
        let id = "settings".to_owned();
        assert_eq!(studio.panel.hear(&Answer::Closed { id }), None);
        studio.panel.hear(&Answer::Closed { id: SHEET.into() });
        assert_eq!(saved.get(), 1);
        assert_eq!(worn, Some(store::space_theme(&studio.backend, SPACE)));
        assert_eq!(studio.panel.worn(SPACE), None);
        for late in [
            dot(Phase::Ended),
            strength(Phase::Ended),
            depth(Phase::Ended),
        ] {
            assert_eq!(studio.panel.hear(&late), None);
        }
        assert_eq!(saved.get(), 1);
    }

    #[test]
    fn each_button_changes_the_theme_and_saves_it() {
        let step = |step| Answer::StepTheme { step };
        let texture = "Denim".to_owned();
        let cases = [
            (step(ThemeStep::AddDot), 1),
            (step(ThemeStep::AddDot), 1),
            (step(ThemeStep::NextHarmony), 1),
            (step(ThemeStep::RemoveDot), 1),
            (Answer::PickTexture { texture }, 1),
            (step(ThemeStep::NextSwatches), 0),
            (Answer::PickSwatch { swatch: 4 }, 1),
            (Answer::PickSwatch { swatch: 99 }, 0),
            (step(ThemeStep::PreviousSwatches), 0),
        ];
        let mut studio = studio();
        for (answer, times) in cases {
            let (saved, _counted) = saves(&studio);
            let before = studio.shown();
            studio.panel.hear(&answer);
            assert_eq!(saved.get(), times, "{answer:?}");
            let is_same = studio.shown() == before;
            assert_eq!(
                is_same,
                answer == Answer::PickSwatch { swatch: 99 },
                "{answer:?}"
            );
        }
    }

    #[test]
    fn a_scheme_is_the_apps_and_a_refusal_is_said() {
        let mut studio = studio();
        let pick = |scheme| Answer::PickScheme { scheme };
        for scheme in [Scheme::Dark, Scheme::Light, Scheme::Auto] {
            studio.panel.hear(&pick(scheme));
            assert_eq!(studio.shown().scheme, scheme);
        }
        let stored = studio.backend.get(&Key::new(LookChoice::MODE));
        assert_eq!(stored, Some("system".into()));
        studio.backend.refuse_writes();
        studio.panel.hear(&strength(Phase::Ended));
        let title = studio.spoken.problem().map(|(title, _)| title);
        assert_eq!(title.as_deref(), Some(NOT_SAVED));
        studio.panel.follow(Backing::Opaque);
        let kept = store::space_theme(&studio.backend, SPACE);
        assert_eq!(studio.panel.worn(SPACE), Some(&kept));
    }
}
