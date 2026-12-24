use layout::{Command, Layout, PaneInstance, Placement, SpaceId, Tab, TabId};
use protocol::{PaneId, PaneState, PaneTypeId, Params};

use crate::error::Result;
use crate::panes::strip::tracking::focus::open_chats::composers_showing;
use crate::panes::surface::kinds::core::core_panes::{
    PICTURE_IN_PICTURE, PLACEMENT, THREAD_ID, chat_params,
};
use crate::panes::surface::kinds::core::serials::Serials;

pub(crate) fn open_view_commands(
    layout: &Layout,
    space: &str,
    pane: (PaneTypeId, Params),
    serials: &Serials,
) -> Result<Vec<Command>> {
    let (type_id, params) = pane;
    if let Some(existing) = layout.find_pane(&type_id, &params) {
        return Ok(focus_commands(layout, &existing.pane_id));
    }
    let composed = promote_composer(layout, (&type_id, &params), serials)?;
    if !composed.is_empty() {
        return Ok(composed);
    }
    let instance = PaneInstance {
        pane_id: PaneId::new(serials.next_pane())?,
        type_id,
        params,
        state: PaneState::default(),
    };
    Ok(open_in_new_tab((serials.next_tab(), space), instance))
}

pub(crate) fn promote_composer(
    layout: &Layout,
    (type_id, params): (&PaneTypeId, &Params),
    serials: &Serials,
) -> Result<Vec<Command>> {
    let chat = params.get(THREAD_ID).filter(|_| type_id.is_chat());
    let Some(chat) = chat else {
        return Ok(Vec::new());
    };
    let holding = composers_showing(layout, &[chat.to_owned()]);
    let Some(pane) = holding.into_iter().next() else {
        return Ok(Vec::new());
    };
    let open = Command::OpenComposed {
        pane: pane.clone(),
        tab: serials.next_tab(),
        floating: params.get(PLACEMENT) == Some(PICTURE_IN_PICTURE),
    };
    let params = chat_params(chat)?;
    Ok(vec![open, Command::SetPaneParams { pane, params }])
}

pub(crate) fn open_at(
    pane: (PaneTypeId, Params),
    (tab, placement): (TabId, Placement),
    serials: &Serials,
) -> Result<Command> {
    let (type_id, params) = pane;
    let instance = PaneInstance {
        pane_id: PaneId::new(serials.next_pane())?,
        type_id,
        params,
        state: PaneState::default(),
    };
    Ok(Command::OpenPane {
        tab,
        instance,
        placement: Some(placement),
    })
}

pub(crate) fn move_to_new_tab(
    (id, space): (TabId, SpaceId),
    pane: PaneId,
    title: String,
) -> [Command; 2] {
    let add = Command::AddTab { id, title, space };
    let carry = Command::MovePaneToTab {
        pane,
        to: id,
        placement: None,
    };
    [add, carry]
}

pub(super) fn into_chat(
    layout: &Layout,
    onto: &PaneId,
    instance: PaneInstance,
) -> Vec<Command> {
    if let Some(existing) = layout.find_pane(&instance.type_id, &instance.params) {
        return focus_commands(layout, &existing.pane_id);
    }
    vec![Command::OpenPaneInGroup {
        instance,
        onto: onto.clone(),
        index: None,
    }]
}

pub(crate) fn extension_tab_commands(
    layout: &Layout,
    onto: &PaneId,
    (instance, context): (PaneInstance, (&str, &str)),
) -> Vec<Command> {
    match held_tab(layout, &instance.type_id, context) {
        Some(held) => reopened(layout, held, instance),
        None => vec![Command::OpenPaneInGroup {
            instance,
            onto: onto.clone(),
            index: None,
        }],
    }
}

pub(crate) fn held_tab<'a>(
    layout: &'a Layout,
    type_id: &PaneTypeId,
    (key, value): (&str, &str),
) -> Option<&'a PaneInstance> {
    let panes = layout.tabs().iter().flat_map(Tab::pane_ids);
    let mut found = panes.filter_map(|pane| layout.pane(&pane));
    found.find(|held| held.type_id == *type_id && held.params.get(key) == Some(value))
}

fn reopened(
    layout: &Layout,
    held: &PaneInstance,
    instance: PaneInstance,
) -> Vec<Command> {
    let changed = held.params != instance.params;
    let update = changed.then(|| Command::SetPaneParams {
        pane: held.pane_id.clone(),
        params: instance.params,
    });
    update
        .into_iter()
        .chain(focus_commands(layout, &held.pane_id))
        .collect()
}

fn open_in_new_tab(
    (id, space): (TabId, &str),
    instance: PaneInstance,
) -> Vec<Command> {
    let add = Command::AddTab {
        id,
        title: String::new(),
        space: SpaceId::new(space),
    };
    let open = Command::OpenPane {
        tab: id,
        instance,
        placement: None,
    };
    vec![add, open]
}

pub(crate) fn focus_commands(
    layout: &Layout,
    pane: &PaneId,
) -> Vec<Command> {
    let tab = layout.tab_of(pane).map(Tab::id);
    let mut commands: Vec<Command> = tab
        .map(|tab| Command::ActivateTab { tab })
        .into_iter()
        .collect();
    commands.push(Command::FocusPane { pane: pane.clone() });
    commands
}

#[cfg(test)]
mod tests {
    use layout::{Edge, TabId};

    use super::*;

    fn chat() -> PaneTypeId {
        PaneTypeId::new("core.chat").unwrap()
    }

    fn thread(id: &str) -> Params {
        Params::default().with("threadId", id).unwrap()
    }

    fn apply(
        layout: &mut Layout,
        commands: Vec<Command>,
    ) {
        for command in commands {
            layout.apply(command).unwrap();
        }
    }

    fn open_all(threads: &[&str]) -> Layout {
        let mut layout = Layout::default();
        let serials = Serials::above(&layout);
        for name in threads {
            let commands =
                open_view_commands(&layout, "", (chat(), thread(name)), &serials).unwrap();
            apply(&mut layout, commands);
        }
        layout
    }

    type Outcome = (usize, usize, Option<&'static str>);

    type Case = (&'static str, &'static [&'static str], Outcome);

    const CASES: &[Case] = &[
        (
            "the first view opens in a new tab",
            &["a"],
            (1, 1, Some("p1")),
        ),
        (
            "every later view gets a tab of its own",
            &["a", "b"],
            (2, 2, Some("p2")),
        ),
        (
            "an open view is revealed instead of opened twice",
            &["a", "b", "a"],
            (2, 2, Some("p1")),
        ),
    ];

    #[test]
    fn opening_a_view_reuses_what_is_already_open() {
        for (name, threads, (tabs, panes, focused)) in CASES {
            let layout = open_all(threads);
            let focus = layout.showing("").and_then(|tab| tab.focused().cloned());
            assert_eq!(
                (layout.tabs().len(), layout.pane_count()),
                (*tabs, *panes),
                "{name}"
            );
            assert_eq!(
                focus.map(|id| id.to_string()),
                focused.map(str::to_owned),
                "{name}: focus"
            );
        }
    }

    fn terminal(pane: &str) -> PaneInstance {
        PaneInstance {
            pane_id: PaneId::new(pane).unwrap(),
            type_id: PaneTypeId::new("core.terminal").unwrap(),
            params: Params::default().with("terminalId", "t1").unwrap(),
            state: PaneState::default(),
        }
    }

    #[test]
    fn a_pane_opened_into_a_chat_joins_its_group_once() {
        let mut layout = open_all(&["a", "b"]);
        let host = PaneId::new("p1").unwrap();
        for pane in ["t", "again"] {
            let commands = into_chat(&layout, &host, terminal(pane));
            apply(&mut layout, commands);
        }
        assert_eq!(layout.pane_count(), 3, "opened once");
        let joined = PaneId::new("t").unwrap();
        let group = layout.tab_of(&joined).and_then(|tab| tab.group_of(&joined));
        assert_eq!(group.and_then(layout::PaneGroup::chat), Some(&host));
    }

    fn open_review(
        layout: &mut Layout,
        (pane, path): (&str, Option<&str>),
    ) {
        let host = PaneId::new("p1").unwrap();
        let params = Params::default().with("threadId", "a").unwrap();
        let params = match path {
            Some(path) => params.with("path", path).unwrap(),
            None => params,
        };
        let opened = PaneInstance {
            pane_id: PaneId::new(pane).unwrap(),
            type_id: PaneTypeId::new("ext.git.review").unwrap(),
            params,
            state: PaneState::default(),
        };
        let commands = extension_tab_commands(layout, &host, (opened, ("threadId", "a")));
        apply(layout, commands);
    }

    #[test]
    fn an_extension_tab_joins_its_chat_once_and_is_told_new_params_when_opened_again() {
        let mut layout = open_all(&["a"]);
        open_review(&mut layout, ("r1", None));
        open_review(&mut layout, ("r2", None));
        assert_eq!(layout.pane_count(), 2, "one review for the thread");
        open_review(&mut layout, ("r3", Some("readme")));
        assert_eq!(layout.pane_count(), 2, "still one");
        let held = layout.pane(&PaneId::new("r1").unwrap()).unwrap();
        assert_eq!(
            held.params.get("path"),
            Some("readme"),
            "the path reaches it"
        );
        let group = layout
            .tab_of(&held.pane_id)
            .and_then(|tab| tab.group_of(&held.pane_id));
        assert_eq!(
            group.and_then(layout::PaneGroup::chat),
            Some(&PaneId::new("p1").unwrap())
        );
    }

    fn dropped(
        layout: &mut Layout,
        thread_name: &str,
        (target, edge): (&str, Edge),
    ) {
        let placement = Placement {
            target: PaneId::new(target).unwrap(),
            edge,
        };
        let serials = Serials::above(layout);
        let command = open_at(
            (chat(), thread(thread_name)),
            (TabId(1), placement),
            &serials,
        )
        .unwrap();
        apply(layout, vec![command]);
    }

    #[test]
    fn a_chat_dropped_on_a_pane_opens_beside_it_on_that_side() {
        let mut layout = open_all(&["a"]);
        dropped(&mut layout, "b", ("p1", Edge::Left));
        let tab = layout.showing("").unwrap();
        assert_eq!(layout.pane_count(), 2, "two panes");
        let names: Vec<_> = tab.pane_ids().iter().map(ToString::to_string).collect();
        assert_eq!(names, ["p2", "p1"], "the new chat is left of the first");
    }

    #[test]
    fn a_chat_that_is_open_is_moved_by_a_drop_never_duplicated() {
        let mut layout = open_all(&["a"]);
        dropped(&mut layout, "b", ("p1", Edge::Left));
        dropped(&mut layout, "a", ("p2", Edge::Right));
        assert_eq!(layout.pane_count(), 2, "still two panes");
        let tab = layout.showing("").unwrap();
        let names: Vec<_> = tab.pane_ids().iter().map(ToString::to_string).collect();
        assert_eq!(names, ["p2", "p1"], "a moved to the right of b");
    }
}
