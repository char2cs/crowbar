use browser::BROWSER_PANE_TYPE;
use layout::{CONSOLE, Command, Layout, PaneInstance, TERMINAL, THREAD_ID};
use protocol::{PaneId, PaneState, PaneTypeId, Params, Result};
use serde::{Deserialize, Serialize};
use serde_json::json;

use crate::panehost::core::serials::Serials;
use crate::panehost::find::tab_context::{context_of, host_pane};
use crate::panehost::open::pane_opener::into_chat;
use crate::panehost::open::terminal_state::{opened_state, without_session};

const UNTITLED: &str = "untitled";
const LINE: &str = "line";

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct PaneSpec {
    #[serde(rename = "type")]
    pub type_id: PaneTypeId,
    pub params: Params,
    pub state: PaneState,
}

impl PaneSpec {
    pub fn open_beside_host(
        self,
        layout: &Layout,
        serials: &Serials,
    ) -> Result<Vec<Command>> {
        let Some(host) = host_pane(layout, &self.params) else {
            return Ok(Vec::new());
        };
        let state = opened_state(&self.type_id, &self.state, layout);
        let pane = PaneId::new(serials.next_pane())?;
        let instance = Self { state, ..self }.instance(pane);
        Ok(into_chat(layout, &host, instance))
    }

    pub fn at_line(
        self,
        line: u32,
    ) -> Result<Self> {
        let mut fields = self.state.as_value().clone();
        let Some(object) = fields.as_object_mut() else {
            return Ok(self);
        };
        object.insert(LINE.to_owned(), serde_json::Value::from(line));
        let state = PaneState::new(fields)?;
        Ok(Self { state, ..self })
    }

    pub fn in_place_of(
        self,
        layout: &Layout,
        (replaced, opened): (&PaneId, PaneId),
    ) -> [Command; 2] {
        let group = layout
            .tab_of(replaced)
            .and_then(|tab| tab.group_of(replaced));
        let index = group.and_then(|group| group.tabs().iter().position(|tab| tab == replaced));
        let open = Command::OpenPaneInGroup {
            instance: self.instance(opened),
            onto: replaced.clone(),
            index,
        };
        let close = Command::ClosePane {
            pane: replaced.clone(),
        };
        [open, close]
    }

    pub(super) fn new(
        type_id: &str,
        params: Params,
        state: PaneState,
    ) -> Result<Self> {
        Ok(Self {
            type_id: PaneTypeId::new(type_id)?,
            params,
            state,
        })
    }

    #[must_use]
    pub fn reopened(instance: &PaneInstance) -> Option<Self> {
        let view = instance.type_id.is_chat() || instance.type_id.is_folder();
        let ide = !view
            && context_of(&instance.params).is_some()
            && instance.state.as_value().get(UNTITLED).is_none();
        let mut spec = ide.then(|| Self::of(instance))?;
        if let Some(state) = without_session(instance) {
            spec.state = state;
        }
        Some(spec)
    }

    pub fn instance(
        self,
        pane_id: PaneId,
    ) -> PaneInstance {
        PaneInstance {
            pane_id,
            type_id: self.type_id,
            params: self.params,
            state: self.state,
        }
    }

    pub fn of(instance: &PaneInstance) -> Self {
        Self {
            type_id: instance.type_id.clone(),
            params: instance.params.clone(),
            state: instance.state.clone(),
        }
    }

    pub fn console(chat: &str) -> Result<Self> {
        let params = Params::default().with(THREAD_ID, chat)?;
        Self::new(CONSOLE, params, PaneState::default())
    }

    pub fn terminal(
        id: &str,
        chat: &str,
        directory: Option<&str>,
    ) -> Result<Self> {
        let params = Params::default()
            .with("terminalId", id)?
            .with(THREAD_ID, chat)?;
        let state = directory.map_or_else(PaneState::default, |dir| {
            PaneState::new(json!({ "directory": dir })).unwrap_or_default()
        });
        Self::new(TERMINAL, params, state)
    }

    pub fn browser(
        id: &str,
        chat: &str,
    ) -> Result<Self> {
        let params = Params::default()
            .with("browserId", id)?
            .with(THREAD_ID, chat)?;
        Self::new(BROWSER_PANE_TYPE, params, PaneState::default())
    }

    pub fn agent_browser(
        id: &str,
        chat: &str,
        url: Option<&str>,
    ) -> Result<Self> {
        let params = Params::default()
            .with("browserId", id)?
            .with(THREAD_ID, chat)?;
        let state = match url {
            Some(url) => PaneState::new(json!({ "url": url }))?,
            None => PaneState::default(),
        };
        Self::new(BROWSER_PANE_TYPE, params, state)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::chat_layout;

    #[test]
    fn a_browser_an_agent_opens_names_its_chat_and_its_first_page() {
        let spec = PaneSpec::agent_browser("b1", "c1", Some("http://a.test/")).unwrap();
        assert_eq!(spec.params.get("threadId"), Some("c1"));
        assert_eq!(spec.state.as_value()["url"], "http://a.test/");
        let blank = PaneSpec::agent_browser("b2", "c1", None).unwrap();
        assert_eq!(blank.state, PaneState::default());
    }

    fn open_into(
        layout: &mut Layout,
        spec: &PaneSpec,
        serials: &Serials,
    ) {
        for command in spec.clone().open_beside_host(layout, serials).unwrap() {
            layout.apply(command).unwrap();
        }
    }

    #[test]
    fn a_new_pane_starts_with_its_state_and_an_open_one_is_only_focused() {
        let (mut layout, serials) = chat_layout("c1");
        for path in ["a.rs", "b.rs"] {
            let spec = PaneSpec::editor("c1", path).unwrap();
            open_into(&mut layout, &spec, &serials);
            let opened = layout.find_pane(&spec.type_id, &spec.params).unwrap();
            assert_eq!(opened.state, spec.state, "{path}");
        }
        let again = PaneSpec::editor("c1", "a.rs").unwrap();
        let again = again.open_beside_host(&layout, &serials).unwrap();
        assert!(
            again
                .iter()
                .all(|c| !matches!(c, Command::OpenPaneInGroup { .. })),
            "no second pane"
        );
    }

    #[test]
    fn a_pane_whose_chat_is_not_open_has_nowhere_to_go() {
        let (layout, serials) = chat_layout("c1");
        let spec = PaneSpec::editor("c2", "a.rs").unwrap();
        let commands = spec.open_beside_host(&layout, &serials).unwrap();
        assert!(commands.is_empty(), "{commands:?}");
    }

    type Case = (
        &'static str,
        fn() -> Result<PaneSpec>,
        (&'static str, &'static str),
    );

    const CASES: [Case; 3] = [
        ("console", || PaneSpec::console("c1"), ("threadId", "c1")),
        (
            "terminal",
            || PaneSpec::terminal("t1", "c1", None),
            ("terminalId", "t1"),
        ),
        (
            "browser",
            || PaneSpec::browser("b1", "c1"),
            ("browserId", "b1"),
        ),
    ];

    #[test]
    fn each_kind_of_pane_identifies_itself_and_its_chat_in_its_params() {
        for (name, spec, (key, expected)) in CASES {
            let params = spec().unwrap().params;
            assert_eq!(params.get(key), Some(expected), "{name}");
            assert_eq!(params.get("threadId"), Some("c1"), "{name}: chat");
        }
    }

    #[test]
    fn terminal_specs_carry_their_directory_or_the_default_state() {
        let placed = PaneSpec::terminal("t1", "c1", Some("/work")).unwrap();
        assert_eq!(placed.state.as_value()["directory"], "/work", "directory");
        let bare = PaneSpec::terminal("t2", "c1", None).unwrap();
        assert_eq!(bare.state, PaneState::default(), "default");
    }

    #[test]
    fn a_file_is_opened_at_the_line_it_was_printed_with() {
        let spec = PaneSpec::editor("c1", "a.rs").unwrap().at_line(7).unwrap();
        let state = spec.state.as_value();
        assert_eq!(
            (&state["path"], &state["line"]),
            (&json!("a.rs"), &json!(7))
        );
    }

    #[test]
    fn a_pane_that_replaces_another_takes_its_place_in_the_strip() {
        let (mut layout, serials) = chat_layout("c1");
        for path in ["a.rs", "b.rs", "c.rs"] {
            let spec = PaneSpec::editor("c1", path).unwrap();
            open_into(&mut layout, &spec, &serials);
        }
        let replaced = PaneSpec::editor("c1", "b.rs").unwrap();
        let replaced = layout.find_pane(&replaced.type_id, &replaced.params);
        let replaced = replaced.unwrap().pane_id.clone();
        let opened = PaneId::new("p9").unwrap();
        let spec = PaneSpec::editor("c1", "d.rs").unwrap();
        for command in spec.in_place_of(&layout, (&replaced, opened.clone())) {
            layout.apply(command).unwrap();
        }
        let group = layout.tabs()[0].group_of(&opened).unwrap();
        let place = group.tabs().iter().position(|tab| *tab == opened);
        assert_eq!((place, group.tabs().len()), (Some(1), 3));
    }
}
