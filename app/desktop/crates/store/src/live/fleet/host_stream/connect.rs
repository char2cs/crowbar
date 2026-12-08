use tokio::sync::mpsc;

use crate::journal_sink::emit;
use crate::live::fleet::host_stream::HostStream;
use crate::live::fleet::host_stream::backoff::Backoff;
use crate::live::fleet::host_stream::ended::Ended;
use crate::live::fleet::host_stream::host_stream_event::HostStreamEvent;
use crate::live::fleet::stream_control::StreamControl;

impl HostStream {
    pub(super) async fn cycle(
        &self,
        controls: &mut mpsc::UnboundedReceiver<StreamControl>,
        backoff: &mut Backoff,
    ) -> Ended {
        let ended = self.connect_once(controls, backoff).await;
        if matches!(ended, Ended::Stopped) {
            return ended;
        }
        let link = ended.link();
        self.hub.edit(|state| {
            state.lose_snapshot(&self.host);
            state.link(&self.host, link);
        });
        if matches!(ended, Ended::UpdateRequired) {
            self.redial.notified().await;
            backoff.reset();
            return ended;
        }
        tokio::select! {
            () = tokio::time::sleep(backoff.wait()) => {},
            () = self.redial.notified() => backoff.reset(),
        }
        ended
    }

    async fn connect_once(
        &self,
        controls: &mut mpsc::UnboundedReceiver<StreamControl>,
        backoff: &mut Backoff,
    ) -> Ended {
        let error = match self.dial.open().await {
            Ok(connection) => return self.session(connection, controls, backoff).await,
            Err(error) => error,
        };
        emit(&HostStreamEvent::Unopened {
            host: &self.host,
            error: &error,
        });
        if error.update_required() {
            return Ended::UpdateRequired;
        }
        Ended::Dropped
    }
}
