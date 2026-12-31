use protocol::{ExtensionStatus, HostId, PairedHost};
use serde_json::Value;
use store::Outcome;
use store::extensions::{PageCall, SlotAction, ThreadSlots, ViewTarget};

pub trait Pages {
    fn hosts(&self) -> Vec<PairedHost>;

    fn agents(&self) -> u64;

    fn slots(
        &self,
        thread: &str,
    ) -> Option<ThreadSlots>;

    fn thread_view(
        &self,
        thread: &str,
    ) -> Option<ViewTarget>;

    fn folder_view(
        &self,
        folder: &str,
    ) -> Option<ViewTarget>;

    fn departed(&self) -> Vec<String>;

    fn statuses(
        &self,
        host: &HostId,
    ) -> Vec<ExtensionStatus>;

    fn call(
        &self,
        space: &str,
        asked: PageCall,
    );

    fn follow_dialog(
        &self,
        asked: (&str, Option<&str>),
        pane: Option<&str>,
        then: &Value,
    ) -> Option<Outcome>;

    fn act(
        &self,
        from: (&str, &str),
        action: &SlotAction,
    ) -> bool;
}
