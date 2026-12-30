use tokio::net::TcpStream;
use tokio_rustls::client::TlsStream;

use crate::host::hosts::Endpoint;

#[derive(Debug)]
pub(crate) struct Dialled {
    pub(crate) endpoint: Endpoint,
    pub(crate) tls: TlsStream<TcpStream>,
}
