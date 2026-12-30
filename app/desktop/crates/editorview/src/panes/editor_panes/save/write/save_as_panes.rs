use protocol::PaneId;

#[derive(Debug, Clone, Copy)]
pub struct SaveAsPanes<'a> {
    pub holder: &'a PaneId,
    pub untitled: &'a PaneId,
}
