use std::rc::Rc;

use gradient::{Backing, SpaceTheme};
use sheet::{Answer, Request, Sheet, Theme};

use crate::phone::panel::theme::kept::Kept;
use crate::phone::panel::theme::picker::Picker;
use crate::phone::panel::theme::picture;
use crate::phone::panel::theme::theme_event::ThemeEvent;
use crate::phone::panel::theme::theme_opening::ThemeOpening;
use crate::phone::swift::said::problem::problem;
use crate::phone::swift::voice::Voice;

const SHEET: &str = "theme";
const NOT_SAVED: &str = "The theme was not saved";

type Opened = (String, Option<(String, Picker)>);

pub struct ThemePanel {
    kept: Kept,
    voice: Rc<dyn Voice>,
    opened: Option<Opened>,
    shown: Option<Theme>,
}

impl ThemePanel {
    #[must_use]
    pub fn new(
        kept: Kept,
        voice: Rc<dyn Voice>,
    ) -> Self {
        Self {
            kept,
            voice,
            opened: None,
            shown: None,
        }
    }

    pub fn open(
        &mut self,
        opening: ThemeOpening,
    ) {
        let picker = |space: String| {
            let picker = Picker::new(self.kept.theme(&space), opening.backing);
            (space, picker)
        };
        let opened = (opening.title, opening.space.map(picker));
        let drawn = self.drawn(&opened);
        self.voice.say(&Request::Show {
            id: SHEET.to_owned(),
            sheet: Sheet::Theme(drawn.clone()),
        });
        self.opened = Some(opened);
        self.shown = Some(drawn);
    }

    #[must_use]
    pub fn worn(
        &self,
        space: &str,
    ) -> Option<&SpaceTheme> {
        let (_, colored) = self.opened.as_ref()?;
        let (colored, picker) = colored.as_ref()?;
        (colored == space).then(|| picker.edit.theme())
    }

    pub fn hear(
        &mut self,
        answer: &Answer,
    ) -> Option<ThemeEvent> {
        self.opened.as_ref()?;
        let is_other = matches!(answer, Answer::Closed { id } if id != SHEET);
        if is_other {
            return None;
        }
        let is_worn = self.color(answer);
        if matches!(answer, Answer::Closed { .. }) {
            self.opened = None;
            return Some(ThemeEvent::Closed);
        }
        if let Answer::PickScheme { scheme } = answer {
            self.tell(self.kept.keep_scheme(*scheme));
        }
        self.show();
        is_worn.then_some(ThemeEvent::Worn)
    }

    fn color(
        &mut self,
        answer: &Answer,
    ) -> bool {
        let Some((space, picker)) = self.colored() else {
            return false;
        };
        let before = picker.edit.theme().clone();
        let unsaved = picker.hear(answer);
        let is_worn = picker.edit.theme() != &before;
        let space = space.clone();
        if let Some(theme) = unsaved {
            self.tell(self.kept.keep_theme(&space, &theme));
        }
        is_worn
    }

    fn colored(&mut self) -> Option<&mut (String, Picker)> {
        self.opened.as_mut()?.1.as_mut()
    }

    pub fn follow(
        &mut self,
        backing: Backing,
    ) {
        let space = self.colored().map(|(space, _)| space.clone());
        let theme = space.map(|space| self.kept.theme(&space));
        if let (Some(theme), Some((_, picker))) = (theme, self.colored()) {
            picker.follow(theme, backing);
        }
        self.show();
    }

    fn drawn(
        &self,
        (title, colored): &Opened,
    ) -> Theme {
        let colors = colored.as_ref();
        Theme {
            title: title.clone(),
            scheme: self.kept.scheme(),
            colors: colors.map(|(_, picker)| picture::colors(picker)),
        }
    }

    fn tell(
        &self,
        done: Result<(), impl std::fmt::Display>,
    ) {
        if let Err(error) = done {
            self.voice.say(&problem((NOT_SAVED, &error.to_string())));
        }
    }

    fn show(&mut self) {
        let Some(opened) = &self.opened else {
            return;
        };
        let drawn = self.drawn(opened);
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
    use settings::{FakeBackend, Key, LookChoice, Read as _, Snapshot, Values};
    use sheet::{Phase, Point, Scheme, ThemeStep};
    use sidebar::{Command, DemoShell};

    use super::*;
    use crate::phone::shown::test_support::desk::Desk;
    use crate::phone::shown::test_support::spoken::Spoken;

    const SPACE: &str = "inv";

    struct Studio {
        backend: FakeBackend,
        desk: Rc<Desk>,
        spoken: Rc<Spoken>,
        panel: ThemePanel,
    }

    fn studio() -> Studio {
        studio_of(Some(SPACE))
    }

    fn studio_of(space: Option<&str>) -> Studio {
        let backend = FakeBackend::new(Snapshot::new(Values::default()));
        let spoken = Rc::new(Spoken::default());
        let desk = Rc::new(Desk::of(DemoShell::rich()));
        let mut panel = ThemePanel::new(
            Kept {
                settings: Rc::new(backend.clone()),
                places: Rc::clone(&desk) as _,
                sink: Rc::clone(&desk) as _,
            },
            Rc::clone(&spoken) as _,
        );
        panel.open(ThemeOpening {
            space: space.map(str::to_owned),
            title: "Inventory".into(),
            backing: Backing::Opaque,
        });
        Studio {
            backend,
            desk,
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

    fn saves(studio: &Studio) -> usize {
        let asked = studio.desk.asked.borrow();
        let is_theme = |command: &&Command| matches!(command, Command::SetSpaceTheme { .. });
        asked.iter().filter(is_theme).count()
    }

    fn kept(studio: &Studio) -> SpaceTheme {
        studio.panel.kept.theme(SPACE)
    }

    #[test]
    fn what_a_finger_drags_is_worn_at_once_and_saved_once() {
        for drag in [dot, strength, depth] {
            let mut studio = studio();
            studio.panel.hear(&drag(Phase::Began));
            studio.panel.hear(&drag(Phase::Moved));
            let worn = studio.panel.worn(SPACE).cloned();
            assert_ne!(worn, Some(kept(&studio)));
            assert_eq!(saves(&studio), 0);
            studio.panel.follow(Backing::Opaque);
            studio.panel.hear(&drag(Phase::Ended));
            assert_eq!(saves(&studio), 1);
            let worn = studio.panel.worn(SPACE).cloned();
            assert_eq!(worn, Some(kept(&studio)));
            let id = SHEET.to_owned();
            assert_eq!(
                studio.panel.hear(&Answer::Closed { id }),
                Some(ThemeEvent::Closed)
            );
            assert_eq!(saves(&studio), 1);
        }
    }

    #[test]
    fn a_sheet_closed_under_the_finger_saves_what_was_worn() {
        let mut studio = studio();
        studio.panel.hear(&dot(Phase::Began));
        let worn = studio.panel.worn(SPACE).cloned();
        let id = "settings".to_owned();
        assert_eq!(studio.panel.hear(&Answer::Closed { id }), None);
        studio.panel.hear(&Answer::Closed { id: SHEET.into() });
        assert_eq!(saves(&studio), 1);
        assert_eq!(worn, Some(kept(&studio)));
        assert_eq!(studio.panel.worn(SPACE), None);
        for late in [
            dot(Phase::Ended),
            strength(Phase::Ended),
            depth(Phase::Ended),
        ] {
            assert_eq!(studio.panel.hear(&late), None);
        }
        assert_eq!(saves(&studio), 1);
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
            let saved = saves(&studio);
            let before = studio.shown();
            studio.panel.hear(&answer);
            assert_eq!(saves(&studio) - saved, times, "{answer:?}");
            let is_same = studio.shown() == before;
            assert_eq!(
                is_same,
                answer == Answer::PickSwatch { swatch: 99 },
                "{answer:?}"
            );
        }
    }

    #[test]
    fn without_a_space_only_the_scheme_is_chosen() {
        let mut studio = studio_of(None);
        let scheme = Scheme::Dark;
        assert_eq!(studio.shown().colors, None);
        assert_eq!(studio.panel.hear(&Answer::PickScheme { scheme }), None);
        assert_eq!(studio.shown().scheme, scheme);
        studio.panel.hear(&strength(Phase::Ended));
        studio.panel.follow(Backing::Opaque);
        assert_eq!(saves(&studio), 0);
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
        studio.desk.refuses.set(true);
        studio.panel.hear(&strength(Phase::Ended));
        let title = studio.spoken.problem().map(|(title, _)| title);
        assert_eq!(title.as_deref(), Some(NOT_SAVED));
        studio.panel.follow(Backing::Opaque);
        assert_eq!(studio.panel.worn(SPACE), Some(&kept(&studio)));
    }
}
