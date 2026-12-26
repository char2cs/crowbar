use protocol::PaneId;

use crate::error::{Error, Result};
use crate::ide::standing::pane_standing::PaneStanding;
use crate::layout::Layout;
use crate::layout::tab::pane_instance::PaneInstance;

pub(crate) enum Home {
    Held(PaneId),
    Tab(usize),
}

impl Home {
    pub(crate) fn of(
        layout: &Layout,
        instance: &PaneInstance,
        onto: &PaneId,
    ) -> Result<Self> {
        if layout.pane(&instance.pane_id).is_some() {
            return Err(Error::DuplicatePane(instance.pane_id.clone()));
        }
        if PaneStanding::of(&instance.type_id) == PaneStanding::Chat {
            return Err(Error::ChatIsNotATab(instance.pane_id.clone()));
        }
        let home = layout.index_of_pane(onto)?;
        Ok(
            match layout.find_pane(&instance.type_id, &instance.params) {
                Some(open_already) => Self::Held(open_already.pane_id.clone()),
                None => Self::Tab(home),
            },
        )
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::identity::tab_id::TabId;
    use crate::layout::command::Command;
    use crate::test_support::group_fixtures::{
        apply, fixture, focused, open_cmd, shown_tab, strips,
    };
    use crate::test_support::tab_fixtures::{editor as pane, id};

    #[test]
    fn a_pane_already_open_is_left_where_it_is_when_opened_behind() {
        let mut layout = fixture();
        let before = layout.clone();
        let instance = PaneInstance {
            pane_id: id("again"),
            ..pane("x")
        };
        let again = Command::OpenPaneBehind {
            instance,
            onto: id("a"),
        };
        apply(&mut layout, again);
        assert_eq!(layout, before);
    }

    struct Reopened {
        name: &'static str,
        existing: &'static str,
        onto: &'static str,
        tab: u64,
        strip: &'static str,
    }

    const REOPENED: &[Reopened] = &[
        Reopened {
            name: "in the same strip",
            existing: "a",
            onto: "b",
            tab: 1,
            strip: "a* b c",
        },
        Reopened {
            name: "in another group",
            existing: "d",
            onto: "a",
            tab: 1,
            strip: "d*",
        },
        Reopened {
            name: "in another tab",
            existing: "z",
            onto: "a",
            tab: 3,
            strip: "z*",
        },
    ];

    #[test]
    fn a_pane_that_is_open_somewhere_is_focused_where_it_is() {
        for case in REOPENED {
            let mut layout = fixture();
            let mut copy = pane(case.existing);
            copy.pane_id = id("copy");
            apply(&mut layout, open_cmd(copy, (case.onto, None)));
            assert_eq!(layout.pane_count(), 14, "{}: nothing new", case.name);
            assert!(layout.pane(&id("copy")).is_none(), "{}: dropped", case.name);
            let all = strips(&layout, case.tab);
            let strip = all.iter().find(|strip| strip.contains(case.existing));
            assert_eq!(strip.map(String::as_str), Some(case.strip), "{}", case.name);
            assert_eq!(shown_tab(&layout), Some(TabId(case.tab)), "{}", case.name);
            assert_eq!(focused(&layout), case.existing, "{}: focus", case.name);
        }
    }
}
