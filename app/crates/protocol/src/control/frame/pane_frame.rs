use std::collections::BTreeMap;

use serde::{Deserialize, Serialize};
use serde_json::Value;

use crate::control::call::EventName;
use crate::control::call::MethodName;
use crate::control::call::RequestId;
use crate::control::config::SettingKey;
use crate::control::frame::sdk_version::SdkVersion;
use crate::control::payload::DisplayText;
use crate::control::payload::ExternalUrl;
use crate::control::payload::FlowRef;
use crate::control::payload::FsPath;
use crate::control::payload::ModalResult;
use crate::control::payload::PaneOpen;
use crate::control::payload::PaneState;
use crate::control::payload::PaneTitle;
use crate::control::payload::PaneToast;
use crate::control::payload::Params;
use crate::control::payload::PromptText;
use crate::control::payload::SpacePath;
use crate::identity::CommandId;
use crate::identity::ExtensionId;
use crate::identity::FolderId;
use crate::identity::PaneTypeId;
use crate::identity::ThreadId;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(
    tag = "kind",
    rename_all = "camelCase",
    rename_all_fields = "camelCase"
)]
pub enum PaneFrame {
    #[serde(rename = "pane.register")]
    Register {
        type_id: PaneTypeId,
        #[serde(rename = "sdkVersion")]
        sdk: SdkVersion,
    },
    #[serde(rename = "pane.open")]
    Open(PaneOpen),
    #[serde(rename = "pane.setTitle")]
    SetTitle {
        title: PaneTitle,
    },
    #[serde(rename = "pane.setParams")]
    SetParams {
        params: Params,
    },
    #[serde(rename = "pane.setState")]
    SetState {
        state: PaneState,
    },
    #[serde(rename = "pane.setDirty")]
    SetDirty {
        dirty: bool,
    },
    #[serde(rename = "pane.setHeight")]
    SetHeight {
        height: u32,
    },
    Request {
        id: RequestId,
        method: MethodName,
        params: Value,
    },
    Subscribe {
        id: RequestId,
        event: EventName,
    },
    Unsubscribe {
        id: RequestId,
    },
    #[serde(rename = "command.run")]
    RunCommand {
        command: CommandId,
    },
    #[serde(rename = "settings.set")]
    SettingsSet {
        version: u32,
        key: SettingKey,
        value: Value,
    },
    #[serde(rename = "shell.openExternal")]
    OpenExternal {
        #[serde(default, skip_serializing_if = "Option::is_none")]
        id: Option<RequestId>,
        url: ExternalUrl,
    },
    #[serde(rename = "shell.reveal")]
    Reveal {
        path: FsPath,
    },
    #[serde(rename = "shell.openFile")]
    OpenFile {
        id: RequestId,
        path: SpacePath,
    },
    #[serde(rename = "shell.openRow")]
    OpenRow {
        id: RequestId,
        folder_id: FolderId,
    },
    #[serde(rename = "shell.openThread")]
    OpenThread {
        id: RequestId,
        thread_id: ThreadId,
    },
    #[serde(rename = "shell.newThread")]
    NewThread {
        id: RequestId,
        #[serde(default, skip_serializing_if = "Option::is_none")]
        folder_id: Option<FolderId>,
        #[serde(default, skip_serializing_if = "Option::is_none")]
        flow: Option<FlowRef>,
        #[serde(default, skip_serializing_if = "Option::is_none")]
        text: Option<PromptText>,
    },
    #[serde(rename = "shell.openSettings")]
    OpenSettings {
        id: RequestId,
    },
    #[serde(rename = "pane.openRefused")]
    OpenRefused {
        #[serde(default, skip_serializing_if = "Option::is_none")]
        title: Option<DisplayText>,
        message: DisplayText,
    },
    #[serde(rename = "shell.toast")]
    Toast(PaneToast),
    #[serde(rename = "document.edit")]
    DocumentEdit {
        text: String,
        revision: u64,
    },
    #[serde(rename = "document.showSource")]
    DocumentShowSource,
    #[serde(rename = "document.save")]
    DocumentSave,
    #[serde(rename = "shell.toastClose")]
    ToastClose {
        key: DisplayText,
    },
    #[serde(rename = "modal.close")]
    ModalClose {
        #[serde(default, skip_serializing_if = "Option::is_none")]
        result: Option<ModalResult>,
    },
    #[serde(rename = "modal.setBusy")]
    ModalSetBusy {
        busy: bool,
    },
    #[serde(rename = "modal.setTitle")]
    ModalSetTitle {
        title: PaneTitle,
    },
    #[serde(rename = "modal.onDismissRequest")]
    ModalHandlesDismiss,
    #[serde(rename = "modal.dismissAnswer")]
    ModalDismissAnswer {
        close: bool,
    },
    #[serde(rename = "panel.context")]
    PanelContext,
    #[serde(rename = "slot.action")]
    SlotAction {
        extension_id: ExtensionId,
        action: CommandId,
        params: BTreeMap<String, String>,
    },
    #[serde(rename = "slot.new-thread.footer.retry")]
    NewThreadFooterRetry,
    #[serde(rename = "window.move")]
    WindowMove,
    #[serde(rename = "window.close")]
    WindowClose,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_shell_service_frames_round_trip() {
        let cases: Vec<String> =
            serde_json::from_str(include_str!("../../../tests/fixtures/pane_frames.json")).unwrap();
        for text in cases {
            let frame: PaneFrame = serde_json::from_str(&text).unwrap();
            assert_eq!(serde_json::to_string(&frame).unwrap(), text);
        }
    }

    #[test]
    fn a_service_frame_with_a_bad_argument_is_refused() {
        let cases = [
            r#"{"kind":"shell.openExternal","url":"file:///etc/passwd"}"#,
            r#"{"kind":"shell.reveal","path":"relative"}"#,
            r#"{"kind":"shell.toast","key":"t1","tone":"shout","title":"x"}"#,
            r#"{"kind":"pane.setParams","params":{"threadId":""}}"#,
            r#"{"kind":"shell.openFile","id":1,"path":"/etc/passwd"}"#,
            r#"{"kind":"shell.openFile","id":1,"path":"a/../../b"}"#,
            r#"{"kind":"shell.openFile","path":"a"}"#,
            r#"{"kind":"shell.openRow","id":1,"folderId":"a/b"}"#,
            r#"{"kind":"shell.openRow","id":1}"#,
            r#"{"kind":"shell.openThread","id":1,"threadId":""}"#,
            r#"{"kind":"shell.newThread","id":1,"flow":"change-workflow"}"#,
            r#"{"kind":"shell.newThread","id":1,"flow":{"id":"no-extension"}}"#,
            r#"{"kind":"shell.openSettings"}"#,
        ];
        for text in cases {
            assert!(serde_json::from_str::<PaneFrame>(text).is_err(), "{text}");
        }
    }
}
