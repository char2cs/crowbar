use protocol::PaneId;

use crate::error::{Error, Result};
use crate::identity::space_id::SpaceId;
use crate::identity::tab_id::TabId;
use crate::layout::Layout;
use crate::layout::command::{Command, pane_commands, tab_commands};
use crate::layout::tab::pane_instance::PaneInstance;

pub(crate) fn execute(
    layout: &mut Layout,
    command: Command,
) -> Result<()> {
    match command {
        Command::Compose { space, instance } => compose(layout, space, instance),
        Command::Discard { pane } => take(layout, &pane).map(drop),
        Command::OpenComposed {
            pane,
            tab,
            floating,
        } => {
            layout.floating.extend(floating.then_some(tab));
            open(layout, &pane, tab)
        },
        _ => Ok(()),
    }
}

fn compose(
    layout: &mut Layout,
    space: SpaceId,
    instance: PaneInstance,
) -> Result<()> {
    if !instance.type_id.is_chat() {
        return Err(Error::NotAChat(instance.pane_id));
    }
    if layout.tab_of(&instance.pane_id).is_some() {
        return Err(Error::DuplicatePane(instance.pane_id));
    }
    let known = layout.composers.take(&instance.pane_id);
    let state = known.map_or_else(|| instance.state.clone(), |(_, held)| held.state);
    let composer = PaneInstance { state, ..instance };
    layout.composers.put(space, composer);
    Ok(())
}

fn take(
    layout: &mut Layout,
    pane: &PaneId,
) -> Result<(SpaceId, PaneInstance)> {
    let taken = layout.composers.take(pane);
    taken.ok_or_else(|| Error::PaneNotFound(pane.clone()))
}

fn open(
    layout: &mut Layout,
    pane: &PaneId,
    tab: TabId,
) -> Result<()> {
    let (space, instance) = take(layout, pane)?;
    tab_commands::add(layout, tab, String::new(), space)?;
    pane_commands::open(layout, tab, instance, None)
}

#[cfg(test)]
mod tests {
    use protocol::{PaneId, PaneState};
    use serde_json::json;

    use crate::error::Error;
    use crate::identity::space_id::SpaceId;
    use crate::identity::tab_id::TabId;
    use crate::layout::Layout;
    use crate::layout::command::Command;
    use crate::layout::history::layout_history::LayoutHistory;
    use crate::layout::tab::Tab;
    use crate::layout::tab::pane_instance::PaneInstance;
    use crate::test_support::layout_fixtures::{add, chat, instance, open, sample};
    use crate::test_support::tab_fixtures::id;

    fn compose(
        space: &str,
        instance: PaneInstance,
    ) -> Command {
        Command::Compose {
            space: SpaceId::new(space),
            instance,
        }
    }

    fn current(
        layout: &Layout,
        space: &str,
    ) -> Option<PaneId> {
        layout.composer(space).map(|found| found.pane_id.clone())
    }

    fn typed(pane: &str) -> Command {
        Command::SetPaneState {
            pane: id(pane),
            state: PaneState::new(json!({ "text": "hi" })).unwrap(),
        }
    }

    fn state_of(
        layout: &Layout,
        pane: &str,
    ) -> Option<PaneState> {
        layout.pane(&id(pane)).map(|found| found.state.clone())
    }

    #[test]
    fn a_composer_is_a_pane_in_no_tab_and_is_never_saved() {
        let mut layout = sample();
        let saved = serde_json::to_value(&layout).unwrap();
        layout.apply(compose("p1", chat("n", "draft-1"))).unwrap();
        let identity = chat("n", "draft-1");
        let found = layout.find_pane(&identity.type_id, &identity.params);
        assert!(found.is_none(), "not found by identity");
        assert!(layout.pane(&id("n")).is_some(), "a pane");
        assert!(layout.tab_of(&id("n")).is_none(), "in no tab");
        assert_eq!(layout.pane_count(), 3, "not counted");
        assert!(layout.pane_ids().any(|pane| pane == id("n")), "listed");
        assert_eq!(current(&layout, "p1"), Some(id("n")), "in its space");
        assert_eq!(current(&layout, ""), None, "and in no other");
        assert_eq!(serde_json::to_value(&layout).unwrap(), saved, "not saved");
        layout.validate().unwrap();
        assert_eq!(
            layout.apply(open(1, instance("n"))),
            Err(Error::DuplicatePane(id("n"))),
            "its id is taken"
        );
    }

    #[test]
    fn a_composer_keeps_what_is_typed_until_it_is_discarded() {
        let mut layout = sample();
        layout.apply(compose("p1", chat("n", "draft-1"))).unwrap();
        layout.apply(typed("n")).unwrap();
        let typed_in = layout.clone();
        layout.apply(Command::FocusPane { pane: id("n") }).unwrap();
        assert_eq!(layout, typed_in, "focusing it changes nothing");
        assert_ne!(state_of(&layout, "n"), Some(PaneState::default()));
        layout.apply(Command::Discard { pane: id("n") }).unwrap();
        assert_eq!(layout, sample(), "gone");
        assert_eq!(
            layout.apply(Command::Discard { pane: id("n") }),
            Err(Error::PaneNotFound(id("n")))
        );
    }

    #[test]
    fn a_sent_composer_moves_into_a_new_shown_tab_as_the_same_pane() {
        let mut layout = sample();
        layout.apply(compose("p1", chat("n", "draft-1"))).unwrap();
        let sent = chat("n", "c9").params;
        let params = Command::SetPaneParams {
            pane: id("n"),
            params: sent.clone(),
        };
        layout.apply(params).unwrap();
        let into = |tab| Command::OpenComposed {
            pane: id("n"),
            tab: TabId(tab),
            floating: false,
        };
        assert_eq!(layout.apply(into(2)), Err(Error::DuplicateTab(TabId(2))));
        assert_eq!(current(&layout, "p1"), Some(id("n")), "refused: kept");
        layout.apply(into(7)).unwrap();
        layout.validate().unwrap();
        assert_eq!(layout.tab_of(&id("n")).map(Tab::id), Some(TabId(7)));
        assert_eq!(layout.showing("p1").map(Tab::id), Some(TabId(7)), "shown");
        let focused = layout.tab(TabId(7)).and_then(Tab::focused);
        assert_eq!(focused, Some(&id("n")), "focused");
        assert_eq!(layout.pane(&id("n")).map(|p| &p.params), Some(&sent));
        assert_eq!(current(&layout, "p1"), None, "no longer a composer");
        assert_eq!(layout.apply(into(8)), Err(Error::PaneNotFound(id("n"))));
    }

    fn floated(tab: u64) -> Command {
        Command::OpenComposed {
            pane: id("n"),
            tab: TabId(tab),
            floating: true,
        }
    }

    #[test]
    fn a_composer_sent_into_a_floating_tab_leaves_the_window_as_it_was() {
        let cases = [("", Some(TabId(2))), ("p1", None)];
        for (space, expected) in cases {
            let mut layout = sample();
            layout.apply(compose(space, chat("n", "draft-1"))).unwrap();
            let before = layout.clone();
            let taken = Err(Error::DuplicateTab(TabId(2)));
            assert_eq!(layout.apply(floated(2)), taken);
            assert_eq!(layout, before, "{space:?}: refused");
            layout.apply(floated(7)).unwrap();
            layout.validate().unwrap();
            assert!(layout.is_floating(TabId(7)), "{space:?}: floating");
            assert_eq!(layout.tab_of(&id("n")).map(Tab::id), Some(TabId(7)));
            let showing = layout.showing(space).map(Tab::id);
            assert_eq!(showing, expected, "{space:?}: window untouched");
        }
    }

    #[test]
    fn only_a_chat_can_be_composed() {
        let mut layout = sample();
        let cases = [
            (compose("p1", instance("n")), Error::NotAChat(id("n"))),
            (
                compose("p1", chat("a", "draft-1")),
                Error::DuplicatePane(id("a")),
            ),
        ];
        for (command, error) in cases {
            assert_eq!(layout.apply(command), Err(error));
            assert_eq!(layout, sample(), "unchanged");
        }
    }

    #[test]
    fn undoing_a_close_takes_the_id_back_from_a_composer_made_since() {
        let mut history = LayoutHistory::default();
        let steps = [
            add(1),
            open(1, chat("a", "c1")),
            Command::ClosePane { pane: id("a") },
            compose("p1", chat("a", "draft-1")),
        ];
        for step in steps {
            history.apply(step).unwrap();
        }
        assert!(history.undo(), "the close is undone");
        history.layout().validate().unwrap();
        assert!(
            history.layout().tab_of(&id("a")).is_some(),
            "back in its tab"
        );
        assert_eq!(current(history.layout(), "p1"), None);
    }
}
