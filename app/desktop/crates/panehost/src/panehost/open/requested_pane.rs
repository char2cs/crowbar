use browser::{BROWSER_PANE_TYPE, PageUrl};
use layout::{EDITOR, THREAD_ID};
use protocol::{DocumentPath, PaneOpen, PaneState};

use crate::error::Result;
use crate::panehost::core::serials::Serials;
use crate::panehost::open::pane_spec::PaneSpec;

impl PaneSpec {
    pub fn requested(
        chat: &str,
        open: PaneOpen,
        serials: &Serials,
    ) -> Result<Self> {
        let kind = open.type_id.as_str();
        if let Some(file) = open.file.as_ref().filter(|_| kind == EDITOR) {
            return Self::document(chat, file);
        }
        if let Some(url) = open.url.as_ref().filter(|_| kind == BROWSER_PANE_TYPE) {
            let page = PageUrl::parse(url.as_str())?;
            let id = serials.next_browser();
            return Ok(Self::agent_browser(&id, chat, Some(page.as_str()))?);
        }
        Ok(Self {
            type_id: open.type_id,
            params: open.params.with(THREAD_ID, chat)?,
            state: PaneState::default(),
        })
    }

    fn document(
        chat: &str,
        file: &DocumentPath,
    ) -> Result<Self> {
        if file.is_host() {
            return Ok(Self::host_file(chat, file.as_str())?);
        }
        Ok(Self::editor(chat, file.as_str())?)
    }
}

#[cfg(test)]
mod tests {
    use layout::Layout;
    use protocol::{ExternalUrl, OpenMode, PaneTypeId, Params};
    use serde_json::json;

    use super::*;

    fn asked(kind: &str) -> PaneOpen {
        PaneOpen {
            type_id: PaneTypeId::new(kind).unwrap(),
            params: Params::default(),
            file: None,
            url: None,
            mode: OpenMode::Kept,
        }
    }

    fn file(path: &str) -> PaneOpen {
        PaneOpen {
            file: Some(DocumentPath::new(path).unwrap()),
            ..asked(EDITOR)
        }
    }

    #[test]
    fn a_page_s_request_becomes_the_pane_it_asks_for_in_its_chat() {
        let page = PaneOpen {
            url: Some(ExternalUrl::new("http://a.test/").unwrap()),
            ..asked(BROWSER_PANE_TYPE)
        };
        let cases = [
            (file("src/a.rs"), json!({"path": "src/a.rs", "fresh": true})),
            (
                file("/etc/hosts"),
                json!({"path": "/etc/hosts", "absolute": true, "fresh": true}),
            ),
            (page, json!({"url": "http://a.test/"})),
            (asked("core.console"), json!(null)),
        ];
        let serials = Serials::above(&Layout::default());
        for (open, state) in cases {
            let kind = open.type_id.clone();
            let spec = PaneSpec::requested("c1", open, &serials).unwrap();
            assert_eq!(spec.type_id, kind, "{state}");
            assert_eq!(spec.params.get(THREAD_ID), Some("c1"), "{state}");
            let expected = PaneState::new(state).unwrap();
            assert_eq!(spec.state, expected, "{kind}");
        }
    }
}
