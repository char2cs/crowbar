use std::sync::Arc;

use supervisor::{DaemonPaths, Supervisor};

#[derive(Debug, Default)]
pub(crate) struct Launched {
    pub(crate) supervisor: Option<Arc<Supervisor>>,
    pub(crate) paths: Option<DaemonPaths>,
}
