use crate::shell::shell_state::ShellState;

impl ShellState {
    pub(crate) fn set_agents_revision(
        &mut self,
        revision: u64,
    ) {
        if let Err(error) = self.host.set_agents_revision(revision) {
            tracing::warn!(%error, "telling panes the agents changed failed");
        }
    }
}

#[cfg(test)]
mod tests {
    use crate::system::test_support::{shell_rig, synced_chat};

    #[test]
    fn a_mounted_pane_hears_that_the_agents_were_saved() {
        let mut rig = shell_rig();
        let pane = synced_chat(&mut rig);
        let register = protocol::PaneFrame::Register {
            type_id: crate::panes::surface::kinds::core::core_panes::chat_type().unwrap(),
            sdk: protocol::SDK_VERSION,
        };
        let text = protocol::encode(&register).unwrap();
        rig.shell.handle_ipc(panehost::IpcMessage { pane, text });

        rig.shell.set_agents_revision(1);

        let frame = r#"{\"sdk\":1,\"kind\":\"agents.changed\"}"#;
        let told = rig.mock.calls().into_iter().any(|call| match call {
            webview::Call::Eval { script, .. } => script.contains(frame),
            _ => false,
        });
        assert!(told, "{:?}", rig.mock.calls());
    }
}
