use std::path::PathBuf;

use browser::PageUpdate;

#[derive(Debug, Clone, PartialEq)]
pub(crate) enum HostReport {
    Pressed,
    PointerMoved { x: f64, y: f64 },
    FilesDropped { paths: Vec<PathBuf>, x: f64, y: f64 },
    Browser(PageUpdate),
    NewWindow(String),
    Failed(String),
    Ended,
    Oversized(usize),
    Coalesced,
}
