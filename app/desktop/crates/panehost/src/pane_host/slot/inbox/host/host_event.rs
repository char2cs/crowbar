use std::path::PathBuf;

use browser::PageUpdate;
use protocol::{
    CommandId, DisplayText, ExtensionId, ExternalUrl, FsPath, MethodName, PaneId, PaneOpen,
    PaneState, PaneTitle, PaneToast, Params, RequestId, SettingKey, Wish,
};
use serde_json::Value;
use std::collections::BTreeMap;

#[derive(Debug, Clone, PartialEq)]
pub enum HostEvent {
    TitleChanged {
        pane: PaneId,
        title: PaneTitle,
    },
    ParamsChanged {
        pane: PaneId,
        params: Params,
    },
    StateChanged {
        pane: PaneId,
        state: PaneState,
    },
    DirtyChanged {
        pane: PaneId,
        dirty: bool,
    },
    StateDiscarded {
        pane: PaneId,
    },
    HeightWanted {
        pane: PaneId,
        height: u32,
    },
    DockChanged {
        pane: PaneId,
        height: u32,
    },
    OpenRequested {
        from: PaneId,
        open: PaneOpen,
    },
    CommandRequested {
        pane: PaneId,
        command: CommandId,
    },
    OpenExternal {
        url: ExternalUrl,
    },
    Reveal {
        path: FsPath,
    },
    Mounted {
        pane: PaneId,
    },
    DocumentEdited {
        pane: PaneId,
        text: String,
        revision: u64,
    },
    SourceRequested {
        pane: PaneId,
    },
    DocumentSaveRequested {
        pane: PaneId,
    },
    SettingRequested {
        pane: PaneId,
        key: SettingKey,
        value: Value,
    },
    HoverChanged {
        pane: PaneId,
        hovered: bool,
    },
    PointerMoved {
        pane: PaneId,
        x: f64,
        y: f64,
    },
    PageFocused {
        pane: PaneId,
    },
    ToastShown {
        pane: PaneId,
        toast: PaneToast,
    },
    ToastClosed {
        pane: PaneId,
        key: DisplayText,
    },
    OpenRefused {
        pane: PaneId,
        title: Option<DisplayText>,
        message: DisplayText,
    },
    BrowserPage {
        pane: PaneId,
        update: PageUpdate,
    },
    FilesDropped {
        pane: PaneId,
        paths: Vec<PathBuf>,
    },
    NewThreadFooterRetried {
        pane: PaneId,
    },
    SlotActionRequested {
        pane: PaneId,
        extension_id: ExtensionId,
        action: CommandId,
        params: BTreeMap<String, String>,
    },
    ModalClosed {
        pane: PaneId,
        result: Option<protocol::ModalResult>,
    },
    ModalBusy {
        pane: PaneId,
        busy: bool,
    },
    PageRequested {
        pane: PaneId,
        id: RequestId,
        extension: ExtensionId,
        method: MethodName,
        params: Value,
        thread: Option<String>,
        folder: Option<String>,
    },
    ModalNeedsApproval {
        pane: PaneId,
    },
    ModalHandlesDismiss {
        pane: PaneId,
    },
    ModalDismissAnswered {
        pane: PaneId,
        close: bool,
    },
    WindowCloseAsked {
        pane: PaneId,
    },
    WishMade {
        pane: PaneId,
        id: RequestId,
        wish: Wish,
    },
    WishChanged {
        pane: PaneId,
        id: RequestId,
        wish: Wish,
    },
    WishDropped {
        pane: PaneId,
        id: RequestId,
    },
}
