use daemonapi::Connection;
use tokio::sync::mpsc;

const QUEUE: usize = 64;

pub(crate) struct Peer {
    pub(crate) frames: mpsc::Sender<String>,
    pub(crate) requests: mpsc::UnboundedReceiver<String>,
}

pub(crate) fn pair() -> (Connection, Peer) {
    let (frames, incoming) = mpsc::channel(QUEUE);
    let (outgoing, requests) = mpsc::unbounded_channel();
    (Connection { incoming, outgoing }, Peer { frames, requests })
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn each_side_hears_what_the_other_sends() {
        let (mut connection, mut peer) = pair();
        peer.frames.send("down".to_owned()).await.unwrap();
        connection.outgoing.send("up".to_owned()).unwrap();
        assert_eq!(connection.incoming.recv().await.as_deref(), Some("down"));
        assert_eq!(peer.requests.recv().await.as_deref(), Some("up"));
    }
}
