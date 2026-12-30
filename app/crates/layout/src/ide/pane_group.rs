pub(crate) mod close_scope;
mod edit;
mod ide_edge;
pub(crate) mod ide_spread;
pub(crate) mod narrow;
pub(crate) mod strip_step;

use protocol::PaneId;
use serde::{Deserialize, Deserializer, Serialize};

use crate::ide::pane_group::ide_spread::IdeSpread;
use crate::ide::pane_group::narrow::Narrow;
use crate::ide::standing::pane_standing::PaneStanding;
use crate::layout::tab::pane_instance::PaneInstance;
use crate::layout::tree::edge::Edge;

pub const DEFAULT_CHAT_SHARE: f32 = 0.45;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct PaneGroup {
    pub(crate) chat: Option<PaneId>,
    pub(crate) tabs: Vec<PaneId>,
    pub(crate) active: Option<PaneId>,
    pub(crate) pinned: usize,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub(crate) fixed: Option<PaneId>,
    pub(crate) editor_open: bool,
    pub(crate) chat_selected: bool,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub(crate) preview: Option<PaneId>,
    #[serde(
        default,
        skip_serializing_if = "Option::is_none",
        deserialize_with = "stored_share"
    )]
    pub(crate) chat_share: Option<f32>,
    #[serde(
        default,
        skip_serializing_if = "Option::is_none",
        deserialize_with = "stored_share"
    )]
    pub(crate) page_share: Option<f32>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub(crate) narrow: Option<Narrow>,
    #[serde(skip)]
    pub(crate) spread: IdeSpread,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub(crate) ide_edge: Option<Edge>,
    #[serde(skip)]
    pub(crate) peeked: Option<Edge>,
}

fn stored_share<'de, D: Deserializer<'de>>(stored: D) -> Result<Option<f32>, D::Error> {
    let value = serde_json::Value::deserialize(stored)?;
    let share = f32::deserialize(&value)
        .inspect_err(|error| tracing::warn!(%error, "a stored chat share is not a number"))
        .unwrap_or_default();
    Ok(Some(share).filter(|share| *share > 0.0 && *share < 1.0))
}

impl PaneGroup {
    pub(crate) fn holding(instance: &PaneInstance) -> Self {
        if PaneStanding::of(&instance.type_id) != PaneStanding::Chat {
            return Self::single(instance.pane_id.clone());
        }
        Self {
            chat: Some(instance.pane_id.clone()),
            tabs: Vec::new(),
            active: None,
            pinned: 0,
            fixed: None,
            editor_open: false,
            chat_selected: true,
            preview: None,
            chat_share: None,
            page_share: None,
            narrow: None,
            spread: IdeSpread::Beside,
            ide_edge: None,
            peeked: None,
        }
    }

    pub(crate) fn single(pane: PaneId) -> Self {
        Self {
            chat: None,
            tabs: vec![pane.clone()],
            active: Some(pane),
            pinned: 0,
            fixed: None,
            editor_open: true,
            chat_selected: false,
            preview: None,
            chat_share: None,
            page_share: None,
            narrow: None,
            spread: IdeSpread::Beside,
            ide_edge: None,
            peeked: None,
        }
    }

    #[must_use]
    pub fn chat(&self) -> Option<&PaneId> {
        self.chat.as_ref()
    }

    #[must_use]
    pub fn tabs(&self) -> &[PaneId] {
        &self.tabs
    }

    #[must_use]
    pub fn active_tab(&self) -> Option<&PaneId> {
        self.active.as_ref()
    }

    #[must_use]
    pub fn editor_open(&self) -> bool {
        self.editor_open || self.peeked.is_some()
    }

    #[must_use]
    pub fn fills(&self) -> bool {
        self.spread == IdeSpread::Cover
    }

    #[must_use]
    pub fn tucks_away(
        &self,
        pane: &PaneId,
    ) -> bool {
        !self.editor_open() && self.tabs.contains(pane)
    }

    #[must_use]
    pub fn chat_selected(&self) -> bool {
        self.chat_selected
    }

    #[must_use]
    pub fn shown(&self) -> Option<&PaneId> {
        let chat = self
            .chat
            .as_ref()
            .filter(|_| self.chat_selected || self.active.is_none());
        chat.or(self.active.as_ref())
    }
}

#[cfg(test)]
mod tests {
    use crate::error::Error;
    use crate::identity::tab_id::TabId;
    use crate::layout::command::Command;
    use crate::layout::stored::model::{load, store};
    use crate::layout::tree::edge::Edge;
    use crate::test_support::fixed_fixtures::{group_of, strip, with_fixed_b};
    use crate::test_support::group_fixtures::{apply, fixture, focused, refuses, strips};
    use crate::test_support::tab_fixtures::{at, id};
    use protocol::{PaneState, PaneTypeId, Params};

    use super::*;

    fn instance(
        name: &str,
        kind: &str,
    ) -> PaneInstance {
        PaneInstance {
            pane_id: PaneId::new(name).unwrap(),
            type_id: PaneTypeId::new(kind).unwrap(),
            params: Params::default(),
            state: PaneState::default(),
        }
    }

    #[test]
    fn a_group_shows_its_chat_until_an_editor_tab_is_selected() {
        let chat = instance("c", PaneTypeId::CHAT);
        let mut group = PaneGroup::holding(&chat);
        assert_eq!(group.shown(), Some(&chat.pane_id), "a lone chat");
        group.tabs = vec![PaneId::new("t").unwrap()];
        group.active = group.tabs.first().cloned();
        assert_eq!(group.shown(), Some(&chat.pane_id), "chat still selected");
        group.chat_selected = false;
        assert_eq!(group.shown(), group.active_tab(), "the tab once selected");
    }

    #[test]
    fn a_folder_pane_holds_the_chat_place_of_its_group() {
        let folder = instance("f", PaneTypeId::FOLDER);
        let group = PaneGroup::holding(&folder);
        assert_eq!(
            group.chat(),
            Some(&folder.pane_id),
            "the folder is top level"
        );
        assert!(group.tabs().is_empty(), "its IDE starts empty");
    }

    #[test]
    fn a_pane_that_is_not_a_chat_starts_a_chatless_group_as_its_tab() {
        let settings = instance("s", PaneTypeId::SETTINGS);
        let group = PaneGroup::holding(&settings);
        assert_eq!(group.chat(), None, "no chat");
        assert_eq!(
            group.tabs(),
            std::slice::from_ref(&settings.pane_id),
            "the tab"
        );
        assert!(group.editor_open(), "its editor shows");
    }

    #[test]
    fn a_chat_cannot_be_dropped_on_its_own_edge() {
        let command = Command::MovePane {
            pane: id("D"),
            placement: at("D", Edge::Left),
        };
        refuses(command, &Error::SamePane(id("D")), "own edge");
    }

    #[test]
    fn swapping_exchanges_places_across_groups_and_keeps_the_focused_pane_shown() {
        let mut layout = fixture();
        apply(
            &mut layout,
            Command::SwapPanes {
                a: id("c"),
                b: id("f"),
            },
        );
        assert_eq!(strips(&layout, 1), ["a b f*", "d*", "e c*"], "places");
        assert_eq!(focused(&layout), "c", "focus follows the pane");
    }

    #[test]
    fn swapping_across_groups_leaves_the_same_panes_pinned() {
        let mut layout = fixture();
        apply(&mut layout, Command::PinPane { pane: id("a") });
        let swap = Command::SwapPanes {
            a: id("a"),
            b: id("f"),
        };
        apply(&mut layout, swap);
        let tab = layout.tab(TabId(1)).unwrap();
        let pinned = |name: &str| {
            let pane = id(name);
            tab.group_of(&pane)
                .is_some_and(|group| group.is_pinned(&pane))
        };
        let seen: Vec<bool> = ["a", "b", "c", "e", "f"].map(pinned).into();
        assert_eq!(seen, [true, false, false, false, false], "only a is pinned");
    }

    #[test]
    fn swapping_inside_a_strip_reorders_it() {
        let mut layout = fixture();
        apply(
            &mut layout,
            Command::SwapPanes {
                a: id("a"),
                b: id("c"),
            },
        );
        assert_eq!(strips(&layout, 1), ["c* b a", "d*", "e f*"], "strip");
        assert_eq!(focused(&layout), "c", "focus");
    }

    #[test]
    fn an_editor_tab_cannot_be_detached_without_its_chat() {
        let mut layout = fixture();
        let before = layout.clone();
        let command = Command::DetachPane {
            pane: id("b"),
            new_tab: TabId(9),
            title: "b".into(),
        };
        assert_eq!(layout.apply(command), Err(Error::NotAChat(id("b"))));
        assert_eq!(layout, before, "unchanged");
    }

    #[test]
    fn a_tab_moved_to_another_tab_joins_the_focused_group_there() {
        let mut layout = fixture();
        let command = Command::MovePaneToTab {
            pane: id("b"),
            to: TabId(3),
            placement: None,
        };
        apply(&mut layout, command);
        assert_eq!(strips(&layout, 1), ["a c*", "d*", "e f*"], "source");
        assert_eq!(strips(&layout, 3), ["z b*"], "destination");
    }

    #[test]
    fn stacked_layouts_survive_the_stored_form() {
        let layout = fixture();
        let bytes = store(&layout, &[]).unwrap();
        assert_eq!(load(&bytes).unwrap().layout(), &layout, "round trip");
    }

    fn stored_group(
        panes: &serde_json::Value,
        active: &str,
        focused: &str,
    ) -> String {
        let terminal = |name: &str| serde_json::json!({"paneId": name, "type": "core.terminal", "params": {"id": name}, "state": null});
        let chat =
            serde_json::json!({"paneId": "c", "type": "core.chat", "params": {}, "state": null});
        let tree = serde_json::json!({"node": "leaf", "chat": "c", "tabs": panes, "active": active,
            "pinned": 0, "editorOpen": true, "chatSelected": false});
        let tab = serde_json::json!({"id": 1, "title": "t", "space": "", "tree": tree,
            "focused": focused, "panes": {"a": terminal("a"), "b": terminal("b"), "c": chat}});
        serde_json::json!({"version": crate::SCHEMA_VERSION, "shown": {"": 1}, "tabs": [tab]})
            .to_string()
    }

    fn share_after_storing(stored: &serde_json::Value) -> f32 {
        let two = serde_json::json!(["a", "b"]);
        let mut document: serde_json::Value =
            serde_json::from_str(&stored_group(&two, "a", "a")).unwrap();
        document["tabs"][0]["tree"]["chatShare"] = stored.clone();
        let bytes = document.to_string().into_bytes();
        let loaded = load(&bytes).unwrap();
        let tab = loaded.layout().tab(TabId(1)).unwrap();
        tab.group_of(&id("c")).unwrap().chat_share()
    }

    #[test]
    fn a_dragged_chat_share_survives_the_stored_form() {
        let mut layout = fixture();
        apply(
            &mut layout,
            Command::ResizeChat {
                pane: id("a"),
                share: 0.7,
            },
        );
        let bytes = store(&layout, &[]).unwrap();
        assert_eq!(load(&bytes).unwrap().layout(), &layout, "round trip");
    }

    #[test]
    fn a_stored_chat_share_no_drag_could_leave_falls_back_to_the_default() {
        assert_eq!(share_after_storing(&serde_json::json!(0.25)), 0.25, "kept");
        for bad in [
            serde_json::json!(0.0),
            serde_json::json!(1.0),
            serde_json::json!(-0.2),
            serde_json::json!(7),
            serde_json::json!("wide"),
            serde_json::Value::Null,
        ] {
            assert_eq!(share_after_storing(&bad), DEFAULT_CHAT_SHARE, "{bad}");
        }
    }

    #[test]
    fn a_stored_group_that_breaks_an_invariant_is_refused() {
        let two = serde_json::json!(["a", "b"]);
        let cases = [
            ("fine", stored_group(&two, "a", "a"), true),
            (
                "empty group",
                stored_group(&serde_json::json!([]), "a", "a"),
                false,
            ),
            ("shows a stranger", stored_group(&two, "zz", "a"), false),
            (
                "repeats a pane",
                stored_group(&serde_json::json!(["a", "a", "b"]), "a", "a"),
                false,
            ),
            (
                "misses a pane",
                stored_group(&serde_json::json!(["a"]), "a", "a"),
                false,
            ),
            (
                "focus on a hidden member",
                stored_group(&two, "a", "b"),
                false,
            ),
        ];
        for (name, document, loads) in cases {
            let loaded = load(document.as_bytes());
            assert_eq!(loaded.is_ok(), loads, "{name}: {loaded:?}");
        }
    }

    #[test]
    fn a_fixed_tab_survives_the_stored_form() {
        let layout = with_fixed_b();
        let loaded = load(&store(&layout, &[]).unwrap()).unwrap();
        assert_eq!(loaded.layout(), &layout, "round trip");
        assert_eq!(strip(loaded.layout()), "=b a c");
    }

    #[test]
    fn a_stored_fixed_tab_out_of_place_is_refused() {
        let cases = [("not first", "c"), ("not a tab", "D"), ("a stranger", "zz")];
        let layout = with_fixed_b();
        let written = String::from_utf8(store(&layout, &[]).unwrap()).unwrap();
        for (name, fixed) in cases {
            let broken = written.replace("\"fixed\":\"b\"", &format!("\"fixed\":\"{fixed}\""));
            assert!(load(broken.as_bytes()).is_err(), "{name}");
        }
    }

    fn asked(
        page_share: Option<u8>,
        narrow: Option<Narrow>,
    ) -> crate::layout::Layout {
        let mut layout = fixture();
        let command = Command::SetIdeDefaults {
            pane: id("A"),
            page_share,
            narrow,
        };
        apply(&mut layout, command);
        layout
    }

    #[test]
    fn what_a_page_asks_survives_the_stored_form() {
        let layout = asked(Some(60), Some(Narrow::Below));
        let loaded = load(&store(&layout, &[]).unwrap()).unwrap();
        assert_eq!(loaded.layout(), &layout, "round trip");
    }

    #[test]
    fn a_layout_stored_before_tabs_were_fixed_or_pages_asked_has_neither() {
        let written = String::from_utf8(store(&fixture(), &[]).unwrap()).unwrap();
        for absent in ["fixed", "pageShare", "narrow"] {
            assert!(!written.contains(absent), "{written}");
        }
        let loaded = load(written.as_bytes()).unwrap();
        let group = group_of(loaded.layout(), "A");
        assert_eq!(group.fixed(), None);
        assert_eq!(group.chat_share(), DEFAULT_CHAT_SHARE);
    }

    #[test]
    fn a_stored_page_share_out_of_range_falls_back_to_the_default() {
        let layout = asked(Some(60), None);
        let written = String::from_utf8(store(&layout, &[]).unwrap()).unwrap();
        let broken = written.replace("\"pageShare\":0.6", "\"pageShare\":7");
        assert_ne!(broken, written, "{written}");
        let loaded = load(broken.as_bytes()).unwrap();
        let group = group_of(loaded.layout(), "A");
        assert_eq!(group.chat_share(), DEFAULT_CHAT_SHARE);
    }
}
