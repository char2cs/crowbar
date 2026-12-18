use tokio::sync::mpsc;

use crate::journal_sink::emit;
use crate::model::live::fleet::host_stream::HostStream;
use crate::model::live::fleet::host_stream::host_stream_event::HostStreamEvent;
use crate::model::live::fleet::host_stream::link::backoff::Backoff;
use crate::model::live::fleet::host_stream::link::ended::Ended;
use crate::model::live::fleet::stream::stream_control::StreamControl;

impl HostStream {
    pub(in super::super) async fn cycle(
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

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use daemonapi::{Dial, Opening};
    use tokio::sync::Notify;

    use super::*;
    use crate::model::live::held::{HostSpec, LinkState};
    use crate::model::live::state::{Hub, State};
    use crate::test_support::{FakeDaemon, local};

    struct Refuses(u16);

    impl Dial for Refuses {
        fn open(&self) -> Opening<'_> {
            let refusal = daemonapi::Error::Refused {
                path: "/v1/hello".into(),
                status: self.0,
                code: None,
                message: "refused".into(),
                data: Box::default(),
            };
            Box::pin(std::future::ready(Err(refusal)))
        }
    }

    fn stream(dial: Arc<dyn Dial>) -> HostStream {
        let client = daemonapi::Client::new(FakeDaemon::shared(), local());
        let spec = HostSpec {
            id: "local".into(),
            name: "L".into(),
            endpoint: None,
        };
        HostStream {
            hub: Hub::new(
                State::new(vec![crate::test_support::slot_on(spec, client.clone())]),
                Arc::new(|| {}),
            ),
            host: "local".into(),
            dial,
            client,
            outcome: Arc::new(|_| {}),
            footers: Arc::new(crate::footer::Footers::new(
                &tokio::runtime::Handle::current(),
                Arc::new(|_| {}),
            )),
            redial: Arc::new(Notify::new()),
        }
    }

    async fn link_after_refusal(status: u16) -> LinkState {
        let stream = stream(Arc::new(Refuses(status)));
        let (_, mut controls) = mpsc::unbounded_channel();
        let ended = stream
            .connect_once(&mut controls, &mut Backoff::default())
            .await;
        ended.link()
    }

    #[tokio::test]
    async fn only_an_update_required_refusal_ends_the_connection_as_update_required() {
        assert_eq!(link_after_refusal(426).await, LinkState::UpdateRequired);
        assert_eq!(link_after_refusal(500).await, LinkState::Down);
    }
}
