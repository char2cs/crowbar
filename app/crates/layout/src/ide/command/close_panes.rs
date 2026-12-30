use std::collections::BTreeSet;

use protocol::PaneId;

use crate::error::{Error, Result};
use crate::layout::Layout;
use crate::layout::command::Command;
use crate::layout::command::pane_commands;
use crate::layout::tab::Tab;
use crate::layout::tab::pane_instance::PaneInstance;

pub(crate) fn close_many(
    layout: &mut Layout,
    panes: &[PaneId],
) -> Result<Vec<PaneInstance>> {
    check_all(layout, panes)?;
    let closed: Result<Vec<Vec<PaneInstance>>> = panes
        .iter()
        .map(|pane| close_if_open(layout, pane))
        .collect();
    Ok(closed?.into_iter().flatten().collect())
}

fn close_if_open(
    layout: &mut Layout,
    pane: &PaneId,
) -> Result<Vec<PaneInstance>> {
    let is_gone_or_stays = layout.pane(pane).is_none() || layout.check_loose(pane).is_err();
    if is_gone_or_stays {
        return Ok(Vec::new());
    }
    pane_commands::close(layout, pane)
}

impl Tab {
    pub fn without(
        self,
        panes: Vec<PaneId>,
    ) -> Result<Option<Self>> {
        let mut alone = Layout::default();
        alone.tabs.push(self);
        alone.apply(Command::ClosePanes { panes })?;
        Ok(alone.tabs.pop())
    }
}

impl Layout {
    #[must_use]
    pub fn closed_by(
        &self,
        command: &Command,
    ) -> Vec<PaneId> {
        match command {
            Command::ClosePane { pane } => self.closed_with(pane),
            Command::ClosePanes { panes } => {
                let mut seen = BTreeSet::new();
                let all = panes.iter().flat_map(|pane| self.closed_with(pane));
                all.filter(|pane| seen.insert(pane.clone())).collect()
            },
            Command::CloseTab { tab } => self.tab(*tab).map_or_else(Vec::new, Tab::pane_ids),
            _ => Vec::new(),
        }
    }

    pub(crate) fn closed_with(
        &self,
        pane: &PaneId,
    ) -> Vec<PaneId> {
        let loose = self.check_loose(pane).is_ok();
        let Some(tab) = self.tab_of(pane).filter(|_| loose) else {
            return Vec::new();
        };
        match tab.group_of(pane).filter(|group| group.top() == Some(pane)) {
            Some(group) => group.members(),
            None => vec![pane.clone()],
        }
    }
}

fn check_all(
    layout: &Layout,
    panes: &[PaneId],
) -> Result<()> {
    let mut seen = BTreeSet::new();
    panes.iter().try_for_each(|pane| {
        layout.index_of_pane(pane)?;
        seen.insert(pane)
            .then_some(())
            .ok_or_else(|| Error::DuplicatePane(pane.clone()))
    })
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::identity::tab_id::TabId;
    use crate::layout::history::layout_history::LayoutHistory;
    use crate::layout::tree::edge::Edge;
    use crate::layout::tree::placement::Placement;
    use crate::test_support::fixed_fixtures::{group_of, strip as fixed_strip, with_fixed_b};
    use crate::test_support::group_fixtures::{
        close as close_one, fixture, focus, focused as focused_name, shown_tab, strips,
    };
    use crate::test_support::layout_fixtures::{chat, stacked, strip};
    use crate::test_support::tab_fixtures::id;

    fn close(names: &[&str]) -> Command {
        Command::ClosePanes {
            panes: names.iter().map(|name| id(name)).collect(),
        }
    }

    fn beside(layout: &mut Layout) {
        let placement = Placement {
            target: id("chat"),
            edge: Edge::Right,
        };
        let open = Command::OpenPane {
            tab: TabId(1),
            instance: chat("z", "other"),
            placement: Some(placement),
        };
        layout.apply(open).unwrap();
        layout.apply(Command::FocusPane { pane: id("a") }).unwrap();
    }

    fn shown_of(layout: &Layout) -> Option<PaneId> {
        let tab = layout.showing("")?;
        let first = tab.pane_ids().into_iter().next()?;
        tab.group_of(&first)
            .and_then(|group| group.active_tab().cloned())
    }

    fn focused(layout: &Layout) -> Option<PaneId> {
        layout.showing("").and_then(|tab| tab.focused().cloned())
    }

    #[test]
    fn a_tab_without_some_panes_keeps_the_rest_and_without_all_is_gone() {
        let tab = crate::test_support::tab_fixtures::tab_with(&["a", "b"]);
        let name = |id: &str| PaneId::new(id).unwrap();
        let kept = tab.clone().without(vec![name("a")]).unwrap().unwrap();
        assert_eq!(kept.pane_ids(), [name("b")]);
        assert_eq!(kept.focused(), Some(&name("b")));
        let both = vec![name("a"), name("b")];
        assert!(tab.clone().without(both).unwrap().is_none());
        assert!(tab.without(vec![name("zz")]).is_err(), "not its pane");
    }

    #[test]
    fn closing_several_panes_leaves_the_rest_of_the_strip_and_a_shown_survivor() {
        let cases = [
            ("some", vec!["b", "d"], "a c e", "e"),
            ("all but the first", vec!["b", "c", "d", "e"], "a", "a"),
            ("all but the last", vec!["a", "b", "c", "d"], "e", "e"),
            ("none", vec![], "a b c d e", "e"),
        ];
        for (name, closing, expected, shown) in cases {
            let mut layout = stacked(&["a", "b", "c", "d", "e"]);
            layout.apply(close(&closing)).unwrap();
            layout.validate().unwrap();
            assert_eq!(strip(&layout), expected, "{name}");
            assert_eq!(shown_of(&layout), Some(id(shown)), "{name}: shown");
        }
    }

    #[test]
    fn closing_a_whole_group_gives_its_space_to_the_neighbour_and_focus_follows() {
        let mut layout = stacked(&["a", "b"]);
        beside(&mut layout);
        layout.apply(close(&["chat", "a", "b"])).unwrap();
        layout.validate().unwrap();
        assert_eq!(
            layout.pane_count(),
            1,
            "z is left, a and b went with the chat"
        );
        assert_eq!(focused(&layout), Some(id("z")), "focus moved to z");
    }

    #[test]
    fn closing_every_pane_of_the_last_tab_closes_the_tab() {
        let mut layout = stacked(&["a", "b"]);
        layout.apply(close(&["a", "chat"])).unwrap();
        assert!(layout.tabs().is_empty(), "no tab is left empty");
    }

    #[test]
    fn a_bad_list_is_refused_without_changes() {
        let cases = [
            (
                "unknown",
                close(&["a", "zz"]),
                Error::PaneNotFound(id("zz")),
            ),
            ("twice", close(&["a", "a"]), Error::DuplicatePane(id("a"))),
        ];
        for (name, command, error) in cases {
            let mut layout = stacked(&["a", "b"]);
            let before = layout.clone();
            assert_eq!(layout.apply(command), Err(error), "{name}");
            assert_eq!(layout, before, "{name}: unchanged");
        }
    }

    #[test]
    fn a_bulk_close_is_one_undo_step_that_brings_back_the_strip_in_order() {
        let mut history = LayoutHistory::new(stacked(&["a", "b", "c", "d"]));
        history.apply(close(&["b", "c"])).unwrap();
        assert_eq!(strip(history.layout()), "a d", "closed");
        assert!(history.undo(), "one step");
        assert_eq!(strip(history.layout()), "a b c d", "restored in order");
        assert!(!history.undo(), "nothing more to undo");
    }

    struct Closing {
        name: &'static str,
        shown: &'static str,
        closed: &'static str,
        strip: &'static str,
        focus: &'static str,
    }

    const CLOSING: &[Closing] = &[
        Closing {
            name: "active first",
            shown: "a",
            closed: "a",
            strip: "b* c",
            focus: "b",
        },
        Closing {
            name: "active middle",
            shown: "b",
            closed: "b",
            strip: "a c*",
            focus: "c",
        },
        Closing {
            name: "active last",
            shown: "c",
            closed: "c",
            strip: "a b*",
            focus: "b",
        },
        Closing {
            name: "hidden member",
            shown: "c",
            closed: "a",
            strip: "b c*",
            focus: "c",
        },
        Closing {
            name: "hidden member while another is shown",
            shown: "a",
            closed: "c",
            strip: "a* b",
            focus: "a",
        },
        Closing {
            name: "the chat of a group",
            shown: "d",
            closed: "D",
            strip: "e f*",
            focus: "f",
        },
        Closing {
            name: "shown in an unfocused group",
            shown: "c",
            closed: "f",
            strip: "e*",
            focus: "c",
        },
        Closing {
            name: "hidden in an unfocused group",
            shown: "c",
            closed: "e",
            strip: "f*",
            focus: "c",
        },
    ];

    #[test]
    fn closing_a_member_shows_its_neighbour_and_hands_over_focus() {
        for case in CLOSING {
            let mut layout = fixture();
            focus(&mut layout, case.shown);
            close_one(&mut layout, case.closed);
            let all = strips(&layout, 1);
            let listed = all.join(" | ");
            assert!(
                all.iter().any(|group| group == case.strip),
                "{}: {listed}",
                case.name
            );
            assert_eq!(focused_name(&layout), case.focus, "{}: {listed}", case.name);
        }
    }

    #[test]
    fn closing_the_chat_of_a_group_gives_its_space_to_the_neighbour() {
        let mut layout = fixture();
        focus(&mut layout, "d");
        close_one(&mut layout, "D");
        assert_eq!(strips(&layout, 1), ["a b c*", "e f*"], "strips");
    }

    #[test]
    fn closing_the_last_pane_of_a_tab_closes_the_tab_and_shows_the_next() {
        let mut layout = fixture();
        focus(&mut layout, "z");
        close_one(&mut layout, "Z");
        assert!(layout.tab(TabId(3)).is_none(), "tab gone");
        assert_eq!(shown_tab(&layout), Some(TabId(2)), "next tab");
    }

    #[test]
    fn closing_many_leaves_the_fixed_tab_and_announces_only_what_goes() {
        let mut layout = with_fixed_b();
        let all = close(&["a", "b", "c"]);
        assert_eq!(layout.closed_by(&all), [id("a"), id("c")], "announced");
        let refused = Command::ClosePane { pane: id("b") };
        assert_eq!(layout.closed_by(&refused), [], "a refused close");
        layout.apply(all).unwrap();
        assert_eq!(fixed_strip(&layout), "=b", "it stays");
        let group = group_of(&layout, "A");
        assert_eq!(group.active_tab(), Some(&id("b")), "and is shown");
    }

    #[test]
    fn a_fixed_tab_closes_with_its_chat() {
        let cases = [
            ("the chat", Command::ClosePane { pane: id("A") }),
            ("the chat listed after it", close(&["b", "A"])),
            ("the chat listed before it", close(&["A", "b"])),
            ("the tab of the window", Command::CloseTab { tab: TabId(1) }),
        ];
        for (name, command) in cases {
            let mut layout = with_fixed_b();
            assert!(layout.closed_by(&command).contains(&id("b")), "{name}");
            layout.apply(command).unwrap();
            assert!(layout.pane(&id("b")).is_none(), "{name}");
        }
    }
}
