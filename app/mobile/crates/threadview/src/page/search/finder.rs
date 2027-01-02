use std::rc::Rc;

use gpui::{Entity, ScrollHandle, Subscription};
use stage::{Slide, Spring, Track, Ways};
use ui::{Extents, TextInput};

use crate::page::search::found::Found;

const PULL: f32 = 210.0;
const GIVE: f32 = 0.1;
const THROW: f32 = 0.16;
const HALF: f32 = 0.5;
pub(crate) const LINE: f32 = 54.0;

pub(crate) struct Finder {
    pub(crate) slide: Slide,
    pub(crate) field: Entity<TextInput>,
    pub(crate) scroll: ScrollHandle,
    pub(crate) found: Rc<Vec<Found>>,
    _typed: Subscription,
}

impl Finder {
    pub(crate) fn new(
        field: Entity<TextInput>,
        typed: Subscription,
    ) -> Self {
        Self {
            slide: Slide::resting(0.0, Spring::Page),
            field,
            scroll: ScrollHandle::new(),
            found: Rc::default(),
            _typed: typed,
        }
    }

    pub(crate) fn track() -> Track {
        Track {
            give: (0.0, GIVE),
            throw: THROW,
            ..Track::between((0.0, 1.0), Ways::alike(PULL))
        }
    }

    pub(crate) fn is_open(&self) -> bool {
        self.slide.target() > HALF
    }

    pub(crate) fn extents(
        &self,
        scale: f32,
    ) -> Extents {
        Extents::Uniform {
            pitch: LINE * scale,
            count: self.found.len(),
        }
    }
}

#[cfg(test)]
mod tests {
    use std::collections::HashSet;

    use gpui::{AppContext as _, TestAppContext};

    use super::*;
    use crate::page::search::finding::recent;
    use crate::test_support::rows::home;
    use crate::test_support::shell::{Shell, project};
    use sidebar::{HostId, SearchSource as _};

    #[gpui::test]
    fn it_has_a_line_for_each_that_is_found(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).expect("ui installs"));
        let field = cx.new(|cx| TextInput::new("Search", cx));
        let mut finder = Finder::new(field, Subscription::new(|| {}));
        assert!(!finder.is_open());
        assert!(finder.extents(1.0).height() <= 0.0);
        let shell = Shell::new(vec![(project("here", "home"), home())]);
        let here = HostId::from("here");
        finder.found = Rc::new(recent(
            &shell.search_spaces(),
            (&here, None),
            &HashSet::new(),
        ));
        assert_eq!(finder.found.len(), 5);
        assert!((finder.extents(2.0).height() - 5.0 * LINE * 2.0).abs() < 0.1);
    }
}
