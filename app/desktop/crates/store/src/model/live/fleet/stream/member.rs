use std::sync::Arc;

use tokio::sync::{Notify, mpsc};
use tokio::task::JoinHandle;

use crate::model::live::fleet::stream::stream_control::StreamControl;

#[derive(Debug)]
pub(crate) struct Member {
    pub(crate) control: mpsc::UnboundedSender<StreamControl>,
    pub(crate) task: JoinHandle<()>,
    pub(crate) redial: Arc<Notify>,
}

impl Member {
    pub(crate) fn tell(
        &self,
        id: &str,
        control: StreamControl,
    ) {
        if self.control.send(control).is_err() {
            tracing::warn!(host = %id, ?control, "the stream task is gone; it cannot be steered");
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn a_control_reaches_the_stream_that_is_told() {
        let (control, mut inbox) = mpsc::unbounded_channel();
        let idle = tokio::spawn(std::future::ready(()));
        let member = Member {
            control,
            task: idle,
            redial: Arc::default(),
        };
        member.tell("lab", StreamControl::Resubscribe);
        let heard = inbox.recv().await;
        assert!(matches!(heard, Some(StreamControl::Resubscribe)));
    }
}
