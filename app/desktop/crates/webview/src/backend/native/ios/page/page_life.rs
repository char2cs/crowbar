use std::sync::{Mutex, MutexGuard, PoisonError};

use crate::backend::native::ios::page::stage::Stage;

#[derive(Debug)]
pub(crate) struct PageLife {
    seen: Mutex<(Stage, bool)>,
}

impl PageLife {
    pub(crate) const fn begun() -> Self {
        Self {
            seen: Mutex::new((Stage::Loading, false)),
        }
    }

    pub(crate) fn begin(&self) {
        self.lock().0 = Stage::Loading;
    }

    pub(crate) fn loaded(&self) {
        self.lock().0 = Stage::Loaded;
    }

    pub(crate) fn end(&self) {
        let mut seen = self.lock();
        seen.0 = match *seen {
            (Stage::Loaded, true) => Stage::Due,
            _ => Stage::Ended,
        };
    }

    pub(crate) fn hide(&self) {
        self.lock().1 = false;
    }

    pub(crate) fn show(&self) {
        let mut seen = self.lock();
        if *seen == (Stage::Ended, false) {
            seen.0 = Stage::Due;
        }
        seen.1 = true;
    }

    pub(crate) fn is_due(&self) -> bool {
        self.lock().0 == Stage::Due
    }

    fn lock(&self) -> MutexGuard<'_, (Stage, bool)> {
        self.seen.lock().unwrap_or_else(PoisonError::into_inner)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Step = fn(&PageLife);

    const LOAD: Step = |life| {
        life.begin();
        life.loaded();
    };
    const END: Step = PageLife::end;
    const SHOW: Step = PageLife::show;
    const HIDE: Step = PageLife::hide;

    type Case = (&'static str, &'static [Step], bool);

    fn after(steps: &[Step]) -> PageLife {
        let life = PageLife::begun();
        for step in steps {
            step(&life);
        }
        life
    }

    #[test]
    fn a_page_that_ios_ended_is_due_when_it_is_seen_and_not_before() {
        const CASES: [Case; 7] = [
            ("alive and seen", &[LOAD, SHOW], false),
            ("ended while hidden", &[LOAD, END], false),
            ("ended while hidden, then shown", &[LOAD, END, SHOW], true),
            ("ended before the eyes", &[LOAD, SHOW, END], true),
            ("ended while it loads", &[SHOW, END], false),
            ("ended twice, still shown", &[SHOW, END, SHOW], false),
            (
                "ended while it loads, shown again",
                &[SHOW, END, HIDE, SHOW],
                true,
            ),
        ];
        for (name, steps, due) in CASES {
            assert_eq!(after(steps).is_due(), due, "{name}");
        }
    }

    #[test]
    fn a_page_that_is_ended_at_every_load_is_loaded_once_for_each_showing() {
        let life = after(&[SHOW, LOAD, END]);
        assert!(life.is_due());
        life.begin();
        life.end();
        assert!(!life.is_due(), "it never became whole");
    }
}
