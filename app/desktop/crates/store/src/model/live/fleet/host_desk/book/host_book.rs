use std::future::Future;
use std::pin::Pin;

use crate::model::live::fleet::host_desk::book::book_error::BookError;
use crate::model::live::fleet::host_desk::book::pairing_request::PairingRequest;

pub type BookFuture<T> = Pin<Box<dyn Future<Output = Result<T, BookError>> + Send>>;

pub trait HostBook: Send + Sync {
    fn probe(
        &self,
        endpoint: &str,
    ) -> BookFuture<String>;

    fn greet(
        &self,
        endpoint: &str,
        fingerprint: &str,
    ) -> BookFuture<()>;

    fn pair(
        &self,
        request: PairingRequest,
    ) -> BookFuture<String>;

    fn unpair(
        &self,
        host: &str,
    ) -> BookFuture<()>;
}
