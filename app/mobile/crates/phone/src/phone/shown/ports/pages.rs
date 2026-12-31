use protocol::{ExtensionStatus, HostId, PairedHost};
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

    fn act(
        &self,
        from: (&str, &str),
        action: &SlotAction,
    ) -> bool;
}
