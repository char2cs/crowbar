use browser::PageUrl;
use layout::Command;
use protocol::{DocumentPath, ExternalUrl, OpenMode, PaneId, PaneOpen, PaneState};

use crate::error::Result;
use crate::panes::strip::tracking::focus::focused_chat::chat_of_pane;
use crate::panes::surface::kinds::core::core_panes::{BROWSER, EDITOR, THREAD_ID};
use crate::panes::surface::kinds::host::pane_opener::open_view_commands;
use crate::panes::surface::kinds::host::pane_spec::PaneSpec;
use crate::shell::shell_state::ShellState;
use crate::shell::shell_state::change::placing::open::preview::{keeping, previewing};

impl ShellState {
    pub(crate) fn requested_open(
        &self,
        from: &PaneId,
        open: PaneOpen,
    ) -> Vec<Command> {
        let mode = open.mode;
        match self.open_for_page(from, open) {
            Ok(commands) => kept_or_previewed(self.history.layout(), commands, mode),
            Err(error) => {
                tracing::warn!(%error, "could not open the pane");
                Vec::new()
            },
        }
    }

    fn open_for_page(
        &self,
        from: &PaneId,
        open: PaneOpen,
    ) -> Result<Vec<Command>> {
        let layout = self.history.layout();
        if open.type_id.extension().is_some() {
            return self.extension_open(from, open);
        }
        if open.type_id.is_chat() {
            return self.chat_commands(open);
        }
        let Some(chat) = chat_of_pane(layout, from) else {
            tracing::warn!(%from, "a pane with no chat asked to open a pane");
            return Ok(Vec::new());
        };
        let kind = open.type_id.as_str();
        if let Some(file) = open.file.as_ref().filter(|_| kind == EDITOR) {
            return self.document_commands(&chat, file);
        }
        if let Some(url) = open.url.as_ref().filter(|_| kind == BROWSER) {
            return self.page_commands(&chat, url);
        }
        self.spec_commands(PaneSpec {
            type_id: open.type_id,
            params: open.params.with(THREAD_ID, chat)?,
            state: PaneState::default(),
        })
    }

    fn chat_commands(
        &self,
        open: PaneOpen,
    ) -> Result<Vec<Command>> {
        let space = self.space_of(&open.params);
        let Some(view) = self.routed_view((open.type_id, open.params)) else {
            return Ok(Vec::new());
        };
        open_view_commands(self.history.layout(), &space, view, &self.serials)
    }

    fn extension_open(
        &self,
        from: &PaneId,
        open: PaneOpen,
    ) -> Result<Vec<Command>> {
        let Some(tab) = self.offered_tab_of(from, &open.type_id) else {
            tracing::warn!(%from, type_id = %open.type_id, "a page may open only its own extension's tabs");
            return Ok(Vec::new());
        };
        self.extension_tab_commands(from, (&tab, open.params))
    }

    fn page_commands(
        &self,
        chat: &str,
        url: &ExternalUrl,
    ) -> Result<Vec<Command>> {
        let page = PageUrl::parse(url.as_str())?;
        let id = self.serials.next_browser();
        self.spec_commands(PaneSpec::agent_browser(&id, chat, Some(page.as_str()))?)
    }

    fn document_commands(
        &self,
        chat: &str,
        file: &DocumentPath,
    ) -> Result<Vec<Command>> {
        let path = file.as_str();
        if file.is_host() {
            return self.spec_commands(PaneSpec::host_file(chat, path)?);
        }
        self.spec_commands(PaneSpec::editor(chat, path)?)
    }
}

fn kept_or_previewed(
    layout: &layout::Layout,
    commands: Vec<Command>,
    mode: OpenMode,
) -> Vec<Command> {
    match mode {
        OpenMode::Kept => keeping(layout, commands),
        OpenMode::Preview => previewing(commands),
    }
}

#[cfg(test)]
mod tests {
    use panehost::IpcMessage;
    use protocol::{PaneFrame, PaneTypeId, Params, encode};

    use super::*;
    use crate::system::test_support::{open_chat, resync, shell_rig};

    fn page_open(
        (kind, file): (&str, Option<&str>),
        mode: OpenMode,
    ) -> PaneOpen {
        PaneOpen {
            type_id: PaneTypeId::new(kind).unwrap(),
            params: Params::default(),
            file: file.map(|path| DocumentPath::new(path).unwrap()),
            url: None,
            mode,
        }
    }

    fn opened_from_the_chat(
        file: &str,
        mode: OpenMode,
    ) -> (Option<String>, Option<serde_json::Value>) {
        let mut rig = shell_rig();
        open_chat(&mut rig.shell, "t1");
        resync(&mut rig);
        let tab = rig.shell.showing().unwrap();
        let chat = tab.pane_ids().into_iter().next().unwrap();
        let frame = PaneFrame::Open(page_open((EDITOR, Some(file)), mode));
        let text = encode(&frame).unwrap();
        let outcome = rig.shell.handle_ipc(IpcMessage {
            pane: chat.clone(),
            text,
        });
        rig.shell.apply(outcome.opens);
        let tab = rig.shell.showing().unwrap();
        let group = tab.group_of(&chat).unwrap();
        let opened = group
            .tabs()
            .last()
            .and_then(|pane| rig.shell.layout().pane(pane));
        let preview = group.preview().map(ToString::to_string);
        (
            preview,
            opened.map(|instance| instance.state.as_value().clone()),
        )
    }

    #[test]
    fn a_page_opens_a_workspace_document_as_a_tab_of_its_chat_kept_or_previewed() {
        for mode in [OpenMode::Kept, OpenMode::Preview] {
            let (preview, state) = opened_from_the_chat("src/a.ts", mode);
            let state = state.expect("an editor tab");
            assert_eq!(state["path"], "src/a.ts", "{mode:?}");
            assert_eq!(preview.is_some(), mode == OpenMode::Preview, "{mode:?}");
        }
    }

    fn shown_after_the_chat_opens((file, mode): (&str, OpenMode)) -> Option<serde_json::Value> {
        let mut rig = shell_rig();
        open_chat(&mut rig.shell, "t1");
        resync(&mut rig);
        let tab = rig.shell.showing().unwrap();
        let chat = tab.pane_ids().into_iter().next().unwrap();
        for kept in ["src/a.ts", "src/pricing.ts"] {
            rig.shell.open_spec(PaneSpec::editor("t1", kept).unwrap());
        }
        resync(&mut rig);
        let frame = PaneFrame::Open(page_open((EDITOR, Some(file)), mode));
        let text = encode(&frame).unwrap();
        let outcome = rig.shell.handle_ipc(IpcMessage { pane: chat, text });
        rig.shell.apply(outcome.opens);
        let layout = rig.shell.layout();
        let editor = layout.find_pane(&PaneTypeId::new(EDITOR).unwrap(), &file_params(file))?;
        let group = layout.tab_of(&editor.pane_id)?.group_of(&editor.pane_id)?;
        let shown = layout.pane(group.shown()?)?;
        Some(shown.state.as_value()["path"].clone())
    }

    fn file_params(file: &str) -> Params {
        let spec = PaneSpec::editor("t1", file).unwrap();
        spec.instance(PaneId::new("probe").unwrap()).params
    }

    const CASES: [(&str, &str, OpenMode); 4] = [
        ("a new file, previewed", "src/b.ts", OpenMode::Preview),
        ("a new file, kept", "src/b.ts", OpenMode::Kept),
        ("an open file, previewed", "src/a.ts", OpenMode::Preview),
        ("an open file, kept", "src/a.ts", OpenMode::Kept),
    ];

    #[test]
    fn a_page_shows_the_file_it_opens_whether_new_or_already_open() {
        for (name, file, mode) in CASES {
            assert_eq!(
                shown_after_the_chat_opens((file, mode)),
                Some(file.into()),
                "{name}"
            );
        }
    }

    #[test]
    fn a_page_with_no_chat_cannot_open_a_pane() {
        let cases = [
            ("core.browser", None),
            ("core.console", None),
            (EDITOR, Some("src/a.ts")),
        ];
        for (kind, file) in cases {
            let rig = shell_rig();
            let open = page_open((kind, file), OpenMode::Kept);
            let nobody = PaneId::new("nobody").unwrap();
            let commands = rig.shell.requested_open(&nobody, open);
            assert!(commands.is_empty(), "{kind}: {commands:?}");
        }
    }

    fn browsers_after_the_chat_opens(url: &str) -> Vec<(Option<String>, serde_json::Value)> {
        let mut rig = shell_rig();
        open_chat(&mut rig.shell, "t1");
        resync(&mut rig);
        let chat = rig.shell.layout().tabs()[0].pane_ids()[0].clone();
        let open = PaneOpen {
            url: Some(ExternalUrl::new(url).unwrap()),
            ..page_open((BROWSER, None), OpenMode::Kept)
        };
        let text = encode(&PaneFrame::Open(open)).unwrap();
        let outcome = rig.shell.handle_ipc(IpcMessage {
            pane: chat.clone(),
            text,
        });
        rig.shell.apply(outcome.opens);
        let tab = &rig.shell.layout().tabs()[0];
        let group = tab.group_of(&chat).unwrap().tabs().to_vec();
        let browsers = group
            .iter()
            .filter_map(|pane| rig.shell.layout().pane(pane));
        browsers
            .filter(|instance| instance.type_id.as_str() == BROWSER)
            .map(|instance| {
                let chat = instance.params.get(THREAD_ID).map(str::to_owned);
                (chat, instance.state.as_value()["url"].clone())
            })
            .collect()
    }

    #[test]
    fn a_page_opens_a_web_link_in_a_browser_tab_of_its_chat() {
        assert_eq!(
            browsers_after_the_chat_opens("https://example.com/docs"),
            [(Some("t1".to_owned()), "https://example.com/docs".into())]
        );
        assert_eq!(
            browsers_after_the_chat_opens("mailto:a@b.c"),
            [],
            "a browser loads no mail link"
        );
    }

    #[test]
    fn a_page_opens_a_host_document_by_its_absolute_path() {
        let (_, state) = opened_from_the_chat("/etc/hosts", OpenMode::Kept);
        let state = state.expect("an editor tab");
        assert_eq!(
            (&state["path"], &state["absolute"]),
            (&"/etc/hosts".into(), &true.into())
        );
    }
}
