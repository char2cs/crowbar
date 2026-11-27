use layout::Command;
use protocol::{DocumentPath, OpenMode, PaneId, PaneOpen, PaneState};

use super::preview::{keeping, previewing};
use crate::error::Result;
use crate::panes::kinds::core_panes::{EDITOR, THREAD_ID};
use crate::panes::kinds::pane_opener::open_view_commands;
use crate::panes::kinds::pane_spec::PaneSpec;
use crate::panes::tracking::focused_chat::chat_of_pane;
use crate::shell::shell_state::ShellState;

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
        if open.type_id.is_chat() {
            let space = self.space_of(&open.params);
            let view = (open.type_id, open.params);
            return open_view_commands(layout, &space, view, &self.serials);
        }
        let Some(chat) = chat_of_pane(layout, from) else {
            tracing::warn!(%from, "a pane with no chat asked to open a pane");
            return Ok(Vec::new());
        };
        match open.file.filter(|_| open.type_id.as_str() == EDITOR) {
            Some(file) => self.document_commands(&chat, &file),
            None => self.spec_commands(PaneSpec {
                type_id: open.type_id,
                params: open.params.with(THREAD_ID, chat)?,
                state: PaneState::default(),
            }),
        }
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
    use crate::test_support::{open_chat, resync, shell_rig};

    fn page_open(
        (kind, file): (&str, Option<&str>),
        mode: OpenMode,
    ) -> PaneOpen {
        PaneOpen {
            type_id: PaneTypeId::new(kind).unwrap(),
            params: Params::default(),
            file: file.map(|path| DocumentPath::new(path).unwrap()),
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
