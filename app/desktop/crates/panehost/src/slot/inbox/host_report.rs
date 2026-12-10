use std::path::PathBuf;

use browser::PageUpdate;

#[derive(Debug, Clone, PartialEq)]
pub(crate) enum HostReport {
    Pressed,
    PointerMoved { x: f64, y: f64 },
    FilesDropped { paths: Vec<PathBuf>, x: f64, y: f64 },
    Browser(PageUpdate),
    Failed(String),
    Oversized(usize),
    Coalesced,
}
