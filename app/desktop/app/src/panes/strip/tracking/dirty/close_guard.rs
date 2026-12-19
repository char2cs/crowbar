use std::collections::BTreeSet;

use layout::{Command, Layout};
use protocol::PaneId;

use crate::panes::strip::tracking::dirty::dirty_panes::DirtyPanes;

pub(crate) fn dirty_among(
    layout: &Layout,
    commands: &[Command],
    flags: &DirtyPanes,
) -> Vec<PaneId> {
    let dirty: BTreeSet<PaneId> = commands
        .iter()
        .flat_map(|command| layout.closed_by(command))
        .filter(|pane| flags.contains(pane))
        .collect();
    dirty.into_iter().collect()
}

pub(crate) fn losing_nothing(
    layout: &Layout,
    commands: Vec<Command>,
    (unsaved, rescued): (&[PaneId], &BTreeSet<PaneId>),
) -> Vec<Command> {
    let kept_text = |pane: &PaneId| rescued.contains(pane) || !unsaved.contains(pane);
    let closes = commands.into_iter();
    closes
        .filter(|command| layout.closed_by(command).iter().all(kept_text))
        .collect()
}

pub(crate) fn split_unsaved(
    layout: &Layout,
    commands: Vec<Command>,
    flags: &DirtyPanes,
) -> (Vec<Command>, Vec<Command>) {
    commands.into_iter().partition(|command| {
        let one = std::slice::from_ref(command);
        dirty_among(layout, one, flags).is_empty()
    })
}

#[cfg(test)]
mod tests {
    use layout::{PaneInstance, TabId};
    use protocol::PaneState;

    use super::*;
    use crate::panes::surface::kinds::core::core_panes::{chat_params, chat_type};

    fn open_chat(id: &str) -> Command {
        let instance = PaneInstance {
            pane_id: PaneId::new(id).unwrap(),
            type_id: chat_type().unwrap(),
            params: chat_params(id).unwrap(),
            state: PaneState::default(),
        };
        Command::OpenPane {
            tab: TabId(1),
            instance,
            placement: None,
        }
    }

    fn layout_with(panes: &[&str]) -> Layout {
        let mut layout = Layout::default();
        let add = Command::AddTab {
            id: TabId(1),
            title: String::new(),
            space: layout::SpaceId::default(),
        };
        layout.apply(add).unwrap();
        for id in panes {
            layout.apply(open_chat(id)).unwrap();
        }
        layout
    }

    fn close(pane: &str) -> Command {
        Command::ClosePane {
            pane: PaneId::new(pane).unwrap(),
        }
    }

    fn close_many(panes: &[&str]) -> Command {
        Command::ClosePanes {
            panes: panes
                .iter()
                .map(|pane| PaneId::new(*pane).unwrap())
                .collect(),
        }
    }

    struct Case {
        name: &'static str,
        commands: Vec<Command>,
        expected: Vec<&'static str>,
    }

    #[test]
    fn only_dirty_panes_the_commands_close_are_named_once_each() {
        let layout = layout_with(&["a", "b", "c"]);
        let flags = DirtyPanes::default();
        flags.mark(PaneId::new("a").unwrap());
        flags.mark(PaneId::new("c").unwrap());
        let cases = [
            Case {
                name: "one dirty pane",
                commands: vec![close("a")],
                expected: vec!["a"],
            },
            Case {
                name: "a clean pane",
                commands: vec![close("b")],
                expected: vec![],
            },
            Case {
                name: "bulk close names each once",
                commands: vec![close("a"), close("a"), close("b")],
                expected: vec!["a"],
            },
            Case {
                name: "a bulk close names the dirty panes among its list",
                commands: vec![close_many(&["a", "b"])],
                expected: vec!["a"],
            },
            Case {
                name: "closing the tab names every dirty pane in it",
                commands: vec![Command::CloseTab { tab: TabId(1) }],
                expected: vec!["a", "c"],
            },
        ];
        for case in cases {
            let named: Vec<String> = dirty_among(&layout, &case.commands, &flags)
                .iter()
                .map(ToString::to_string)
                .collect();
            assert_eq!(named, case.expected, "{}", case.name);
        }
    }

    type Rescued = (&'static [&'static str], &'static [&'static str]);

    const RESCUED: [Rescued; 3] = [
        (&["a", "c"], &["a", "b"]),
        (&[], &["b"]),
        (&["a"], &["a", "b"]),
    ];

    #[test]
    fn only_closes_over_rescued_or_saved_panes_are_left() {
        let layout = layout_with(&["a", "b", "c"]);
        let id = |pane: &&str| PaneId::new(*pane).unwrap();
        let unsaved: Vec<PaneId> = ["a", "c"].iter().map(id).collect();
        for (rescued, closed) in RESCUED {
            let rescued: BTreeSet<PaneId> = rescued.iter().map(id).collect();
            let commands = vec![close("a"), close("b")];
            let left = losing_nothing(&layout, commands, (&unsaved, &rescued));
            let expected: Vec<Command> = closed.iter().map(|pane| close(pane)).collect();
            assert_eq!(left, expected, "{rescued:?}");
        }
    }

    #[test]
    fn commands_that_close_nothing_name_nothing() {
        let layout = layout_with(&["a"]);
        let flags = DirtyPanes::default();
        flags.mark(PaneId::new("a").unwrap());
        let focus = Command::FocusPane {
            pane: PaneId::new("a").unwrap(),
        };
        let named = dirty_among(&layout, &[focus], &flags);
        assert!(named.is_empty(), "closes nothing: {named:?}");
    }
}
