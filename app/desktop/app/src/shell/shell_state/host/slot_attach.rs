#[derive(Debug, PartialEq, Eq)]
pub(crate) struct SlotAttach {
    pub(crate) extension: String,
    pub(crate) attachment_type: String,
    pub(crate) blob: String,
}
