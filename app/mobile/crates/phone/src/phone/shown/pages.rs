use protocol::{ExtensionStatus, HostId, PairedHost};
use store::extensions::{PageCall, SlotAction, ThreadSlots};

pub trait Pages {
    fn hosts(&self) -> Vec<PairedHost>;

    fn agents(&self) -> u64;

    fn slots(
        &self,
        thread: &str,
    ) -> Option<ThreadSlots>;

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
