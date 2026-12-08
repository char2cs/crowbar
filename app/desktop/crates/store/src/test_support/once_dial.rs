use std::sync::Mutex;

use daemonapi::{Connection, Dial, Opening};

pub(crate) struct OnceDial(Mutex<Option<Connection>>);

impl OnceDial {
    pub(crate) fn of(connection: Connection) -> Self {
        Self(Mutex::new(Some(connection)))
    }
}

fn refused_when_used(taken: Option<Connection>) -> daemonapi::Result<Connection> {
    taken.ok_or_else(|| daemonapi::Error::Stream("used".into()))
}

impl Dial for OnceDial {
    fn open(&self) -> Opening<'_> {
        let taken = self.0.lock().ok().and_then(|mut slot| slot.take());
        Box::pin(std::future::ready(refused_when_used(taken)))
    }
}
