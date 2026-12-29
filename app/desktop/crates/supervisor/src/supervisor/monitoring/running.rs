use tokio::process::Child;
use tokio::sync::{mpsc, oneshot};

use crate::supervisor::watchdog::Guard;

pub(crate) struct Running {
    pub(crate) _watchdog: Guard,
    pub(crate) child: Child,
    pub(crate) wedged: mpsc::Receiver<oneshot::Sender<()>>,
    pub(crate) healthy: mpsc::Receiver<()>,
}
