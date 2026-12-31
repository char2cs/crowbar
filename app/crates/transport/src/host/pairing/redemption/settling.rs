mod book;
mod joined;
mod parting_event;
mod record;
mod revoke;
mod unrecorded;

pub(crate) use book::Book;
pub use joined::Joined;

use std::future::Future;

use tokio::sync::oneshot;

use crate::error::Error;
use crate::host::hosts::KnownHost;
use crate::host::pairing::redemption::redeemed::Redeemed;
use crate::host::pairing::redemption::settling::parting_event::PartingEvent;
use crate::host::pairing::redemption::settling::record::{record, restore};
use crate::host::pairing::redemption::settling::revoke::revoke;
use crate::proxy::journal_sink::emit;
use crate::transport::remote::secrets::credential_io;

type Told = oneshot::Sender<Result<Joined, Error>>;

impl Book {
    pub(crate) async fn settle(
        self,
        redeeming: impl Future<Output = Result<Redeemed, Error>> + Send + 'static,
        place: impl FnOnce(&Redeemed) -> KnownHost + Send + 'static,
    ) -> Result<Joined, Error> {
        let (tell, told) = oneshot::channel();
        tokio::spawn(async move {
            match redeeming.await {
                Ok(redeemed) => self.keep(place(&redeemed), redeemed, tell).await,
                Err(error) => drop(tell.send(Err(error))),
            }
        });
        let gone = |gone: oneshot::error::RecvError| Err(Error::BlockingTask(gone.to_string()));
        told.await.unwrap_or_else(gone)
    }

    async fn keep(
        &self,
        known: KnownHost,
        mut redeemed: Redeemed,
        tell: Told,
    ) {
        if tell.is_closed() {
            return self.part(&mut redeemed).await;
        }
        let previous = self.registry.known(&self.host_id);
        if let Err(unrecorded) = record(self, known, &redeemed.credential).await {
            let revoked = revoke(&mut redeemed, self.held.as_ref()).await;
            return drop(tell.send(Err(unrecorded.told(&redeemed.endpoint, revoked))));
        }
        if is_accepted(tell, redeemed.client_id.clone()).await {
            return;
        }
        if let Err(error) = self.forget(previous).await {
            emit(&PartingEvent::NotRestored { error: &error });
        }
        self.part(&mut redeemed).await;
    }

    async fn forget(
        &self,
        previous: Option<KnownHost>,
    ) -> Result<(), Error> {
        restore(self, previous).await?;
        let Book {
            tokens, host_id, ..
        } = self;
        match &self.held {
            Some(held) => credential_io::persist_credential(tokens, host_id, held).await,
            None => credential_io::forget(tokens, host_id).await,
        }
    }

    async fn part(
        &self,
        redeemed: &mut Redeemed,
    ) {
        if let Err(error) = revoke(redeemed, self.held.as_ref()).await {
            emit(&PartingEvent::NotRevoked { error: &error });
        }
    }
}

async fn is_accepted(
    tell: Told,
    client_id: String,
) -> bool {
    let (accepted, heard) = oneshot::channel();
    let joined = Joined {
        client_id,
        accepted,
    };
    drop(tell.send(Ok(joined)));
    heard.await.is_ok()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn a_pairing_nobody_waits_for_is_not_accepted() {
        let (tell, told) = oneshot::channel();
        drop(told);
        assert!(!is_accepted(tell, "c1".to_owned()).await);
    }
}
