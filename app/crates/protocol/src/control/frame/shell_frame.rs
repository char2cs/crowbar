use serde::{Deserialize, Serialize};
use serde_json::Value;

use crate::control::call::EventName;
use crate::control::call::RequestId;
use crate::control::call::{ResponsePart, RpcResponse};
use crate::control::config::KeyBinding;
use crate::control::config::SettingValues;
use crate::control::config::ThemeTokens;
use crate::control::lifecycle::Lifecycle;
use crate::control::payload::AttachmentType;
use crate::control::payload::BlockRenderer;
use crate::control::payload::Breakpoint;
use crate::control::payload::Chip;
use crate::control::payload::ComposerAction;
use crate::control::payload::DisplayText;
use crate::control::payload::ExtensionStatus;
use crate::control::payload::Footer;
use crate::control::payload::FooterState;
use crate::control::payload::Notice;
use crate::control::payload::PairedHost;
use crate::control::payload::PaneState;
use crate::control::payload::PanelContext;
use crate::control::payload::Params;
use crate::control::payload::SlotItems;
use crate::control::payload::WindowHeader;
use crate::control::surround::{ShellPart, Surroundings, VisibleHeight};
use crate::control::wish::answer::wish_answer::WishAnswer;
use crate::error::Result;
use crate::identity::ExtensionId;
use crate::identity::PaneId;
use crate::identity::SpaceId;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(
    tag = "kind",
    rename_all = "camelCase",
    rename_all_fields = "camelCase"
)]
pub enum ShellFrame {
    Lifecycle {
        pane_id: PaneId,
        event: Lifecycle,
        params: Params,
        state: PaneState,
    },
    #[serde(rename = "pane.save")]
    Save,
    #[serde(rename = "shell.pressed")]
    ShellPressed,
    Response(RpcResponse),
    #[serde(rename = "response.part")]
    ResponsePart(ResponsePart),
    #[serde(rename = "extension.event")]
    ExtensionEvent {
        extension_id: ExtensionId,
        #[serde(skip_serializing_if = "Option::is_none")]
        space_id: Option<SpaceId>,
        name: EventName,
        payload: Value,
    },
    #[serde(rename = "extension.status")]
    ExtensionStatus(ExtensionStatus),
    Keybindings {
        bindings: Vec<KeyBinding>,
    },
    #[serde(rename = "protocol.error")]
    ProtocolError {
        message: DisplayText,
    },
    Theme {
        tokens: ThemeTokens,
    },
    Breakpoints {
        cleared: Vec<Breakpoint>,
    },
    #[serde(rename = "chat.zoom")]
    ChatZoom {
        percent: u16,
    },
    Settings {
        version: u32,
        values: SettingValues,
    },
    Hosts {
        hosts: Vec<PairedHost>,
    },
    #[serde(rename = "chats.held")]
    ChatsHeld {
        chats: Vec<String>,
    },
    #[serde(rename = "agents.changed")]
    AgentsChanged,
    #[serde(rename = "document.text")]
    DocumentText {
        text: String,
        revision: u64,
    },
    #[serde(rename = "files.dropped")]
    FilesDropped {
        paths: Vec<String>,
        x: f64,
        y: f64,
    },
    #[serde(rename = "modal.dismissRequest")]
    ModalDismissRequest,
    #[serde(rename = "panel.context")]
    PanelContext(PanelContext),
    #[serde(rename = "panel.contextChange")]
    PanelContextChange(PanelContext),
    #[serde(rename = "slot.thread-header.chips")]
    ThreadHeaderChips {
        items: SlotItems<Chip>,
    },
    #[serde(rename = "slot.thread.notices")]
    ThreadNotices {
        items: SlotItems<Notice>,
    },
    #[serde(rename = "slot.new-thread.footer")]
    NewThreadFooter {
        items: SlotItems<Footer>,
    },
    #[serde(rename = "slot.new-thread.footer.state")]
    NewThreadFooterState(FooterState),
    #[serde(rename = "slot.composer.actions")]
    ComposerActions {
        items: SlotItems<ComposerAction>,
    },
    #[serde(rename = "slot.attachment-types")]
    AttachmentTypes {
        items: SlotItems<AttachmentType>,
    },
    #[serde(rename = "slot.block-renderers")]
    BlockRenderers {
        items: SlotItems<BlockRenderer>,
    },
    #[serde(rename = "slot.composer.attach")]
    ComposerAttach {
        type_id: DisplayText,
        blob_key: DisplayText,
    },
    #[serde(rename = "window.header")]
    WindowHeader(WindowHeader),
    #[serde(rename = "shell.draws")]
    ShellDraws {
        parts: Vec<ShellPart>,
    },
    Surroundings(Surroundings),
    #[serde(rename = "visible.height")]
    VisibleHeight(VisibleHeight),
    #[serde(rename = "sheet.answer")]
    SheetAnswer {
        id: RequestId,
        answer: WishAnswer,
    },
}

impl ShellFrame {
    pub fn answering(response: RpcResponse) -> Result<Vec<Self>> {
        let parts = ResponsePart::split(response.id(), &serde_json::to_string(&response)?);
        if parts.len() == 1 {
            return Ok(vec![Self::Response(response)]);
        }
        Ok(parts.into_iter().map(Self::ResponsePart).collect())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::control::call::RpcOutcome;
    use crate::protocol::MAX_FRAME_BYTES;

    #[test]
    fn the_shell_frames_have_the_shape_the_pane_sdk_reads() {
        let cases: Vec<String> =
            serde_json::from_str(include_str!("../../../tests/fixtures/shell_frames.json"))
                .unwrap();
        for text in cases {
            let frame: ShellFrame = serde_json::from_str(&text).unwrap();
            assert_eq!(serde_json::to_string(&frame).unwrap(), text);
        }
    }

    #[test]
    fn an_answer_is_one_frame_until_it_no_longer_fits() {
        let cases = [("small", 1, true), ("large", MAX_FRAME_BYTES, false)];
        for (name, size, whole) in cases {
            let outcome = RpcOutcome::Ok("x".repeat(size).into());
            let response = RpcResponse::new(RequestId::new(1), outcome);
            let frames = ShellFrame::answering(response.clone()).unwrap();
            assert_eq!(frames == [ShellFrame::Response(response)], whole, "{name}");
            assert_eq!(frames.len() == 1, whole, "{name}");
        }
    }
}
