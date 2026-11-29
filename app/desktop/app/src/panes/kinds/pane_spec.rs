use layout::{Command, Layout, PaneInstance};
use protocol::{PaneId, PaneState, PaneTypeId, Params};
use serde::{Deserialize, Serialize};
use serde_json::json;

use crate::error::Result;
use crate::panes::kinds::core_panes::{BROWSER, CONSOLE, REVIEW, TERMINAL, THREAD_ID};
use crate::panes::kinds::pane_opener::into_chat;
use crate::panes::kinds::serials::Serials;
use crate::panes::terminals::terminal_ids::opened_state;
use crate::panes::tracking::focused_chat::chat_pane;

mod file_specs;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub(crate) struct PaneSpec {
    #[serde(rename = "type")]
    pub(crate) type_id: PaneTypeId,
    pub(crate) params: Params,
    pub(crate) state: PaneState,
}

impl PaneSpec {
    pub(crate) fn open_in_chat(
        self,
        layout: &Layout,
        serials: &Serials,
    ) -> Result<Vec<Command>> {
        let chat = self.params.get(THREAD_ID);
        let Some(host) = chat.and_then(|chat| chat_pane(layout, chat)) else {
            return Ok(Vec::new());
        };
        let state = opened_state(&self.type_id, &self.state, layout);
        let pane = PaneId::new(serials.next_pane())?;
        let instance = Self { state, ..self }.instance(pane);
        Ok(into_chat(layout, &host, instance))
    }

    fn new(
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

    pub(crate) fn instance(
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

    pub(crate) fn of(instance: &PaneInstance) -> Self {
        Self {
            type_id: instance.type_id.clone(),
            params: instance.params.clone(),
            state: instance.state.clone(),
        }
    }

    pub(crate) fn review(
        chat: &str,
        reveal: Option<&str>,
    ) -> Result<Self> {
        let params = Params::default().with(THREAD_ID, chat)?;
        let state = reveal.map(|path| PaneState::new(json!({ "reveal": path })));
        Self::new(REVIEW, params, state.transpose()?.unwrap_or_default())
    }

    pub(crate) fn console(chat: &str) -> Result<Self> {
        let params = Params::default().with(THREAD_ID, chat)?;
        Self::new(CONSOLE, params, PaneState::default())
    }

    pub(crate) fn terminal(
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

    pub(crate) fn browser(
        id: &str,
        chat: &str,
    ) -> Result<Self> {
        let params = Params::default()
            .with("browserId", id)?
            .with(THREAD_ID, chat)?;
        Self::new(BROWSER, params, PaneState::default())
    }

    pub(crate) fn agent_browser(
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
        Self::new(BROWSER, params, state)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::panes::kinds::core_panes::chat_type;
    use crate::panes::kinds::pane_opener::open_view_commands;

    #[test]
    fn a_browser_an_agent_opens_names_its_chat_and_its_first_page() {
        let spec = PaneSpec::agent_browser("b1", "c1", Some("http://a.test/")).unwrap();
        assert_eq!(spec.params.get("threadId"), Some("c1"));
        assert_eq!(spec.state.as_value()["url"], "http://a.test/");
        let blank = PaneSpec::agent_browser("b2", "c1", None).unwrap();
        assert_eq!(blank.state, PaneState::default());
    }

    fn with_a_chat() -> (Layout, Serials) {
        let mut layout = Layout::default();
        let serials = Serials::above(&layout);
        let params = crate::panes::kinds::core_panes::chat_params("c1").unwrap();
        let chat = (chat_type().unwrap(), params);
        for command in open_view_commands(&layout, "", chat, &serials).unwrap() {
            layout.apply(command).unwrap();
        }
        (layout, serials)
    }

    fn open_into(
        layout: &mut Layout,
        spec: &PaneSpec,
        serials: &Serials,
    ) {
        for command in spec.clone().open_in_chat(layout, serials).unwrap() {
            layout.apply(command).unwrap();
        }
    }

    #[test]
    fn a_new_pane_starts_with_its_state_and_an_open_one_is_only_focused() {
        let (mut layout, serials) = with_a_chat();
        for path in ["a.rs", "b.rs"] {
            let spec = PaneSpec::editor("c1", path).unwrap();
            open_into(&mut layout, &spec, &serials);
            let opened = layout.find_pane(&spec.type_id, &spec.params).unwrap();
            assert_eq!(opened.state, spec.state, "{path}");
        }
        let again = PaneSpec::editor("c1", "a.rs").unwrap();
        let again = again.open_in_chat(&layout, &serials).unwrap();
        assert!(
            again
                .iter()
                .all(|c| !matches!(c, Command::OpenPaneInGroup { .. })),
            "no second pane"
        );
    }

    #[test]
    fn a_pane_whose_chat_is_not_open_has_nowhere_to_go() {
        let (layout, serials) = with_a_chat();
        let spec = PaneSpec::editor("c2", "a.rs").unwrap();
        let commands = spec.open_in_chat(&layout, &serials).unwrap();
        assert!(commands.is_empty(), "{commands:?}");
    }

    type Case = (
        &'static str,
        fn() -> Result<PaneSpec>,
        (&'static str, &'static str),
    );

    const CASES: [Case; 4] = [
        ("console", || PaneSpec::console("c1"), ("threadId", "c1")),
        (
            "review",
            || PaneSpec::review("c1", None),
            ("threadId", "c1"),
        ),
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
}
