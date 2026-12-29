use std::path::PathBuf;
use std::sync::Arc;

use tokio::sync::{mpsc, oneshot};
use tokio_util::sync::CancellationToken;

use crate::boot::config::Timings;
use crate::supervisor::daemon::Bus;
use crate::supervisor::daemon::Clock;

pub(crate) struct WatchContext {
    pub(crate) socket: PathBuf,
    pub(crate) pid: Option<u32>,
    pub(crate) timings: Timings,
    pub(crate) bus: Arc<Bus>,
    pub(crate) wedged: mpsc::Sender<oneshot::Sender<()>>,
    pub(crate) healthy: mpsc::Sender<()>,
    pub(crate) cancel: CancellationToken,
    pub(crate) clock: Clock,
}
