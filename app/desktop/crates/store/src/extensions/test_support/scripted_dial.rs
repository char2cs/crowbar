use std::collections::VecDeque;
use std::sync::Mutex;

use daemonapi::{Connection, Dial, Error, Opening};

pub(crate) struct ScriptedDial(Mutex<VecDeque<Connection>>);

impl ScriptedDial {
    pub(crate) fn of(connections: Vec<Connection>) -> Self {
        Self(Mutex::new(connections.into()))
    }
}

impl Dial for ScriptedDial {
    fn open(&self) -> Opening<'_> {
        let next = self.0.lock().ok().and_then(|mut queue| queue.pop_front());
        let opened = next.ok_or_else(|| Error::Stream("no more connections".into()));
        Box::pin(std::future::ready(opened))
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::extensions::test_support::peer::pair;

    #[tokio::test]
    async fn the_script_opens_its_connections_in_order_then_refuses() {
        let (first, mut peer) = pair();
        let dial = ScriptedDial::of(vec![first]);
        let opened = dial.open().await.unwrap();
        opened.outgoing.send("hello".to_owned()).unwrap();
        assert_eq!(peer.requests.recv().await.as_deref(), Some("hello"));
        assert!(dial.open().await.is_err());
    }
}
