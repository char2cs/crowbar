use std::net::SocketAddr;
use std::sync::{Arc, Mutex};

use rustls::pki_types::{CertificateDer, PrivateKeyDer, PrivatePkcs8KeyDer};
use tokio::net::{TcpListener, TcpStream};
use tokio::sync::watch;
use tokio_rustls::TlsAcceptor;

use crate::http_daemon::{Handler, Log, serve_http};

pub(crate) struct TlsHost {
    pub(crate) addr: SocketAddr,
    pub(crate) cert_der: Vec<u8>,
    pub(crate) log: Log,
    open: watch::Sender<()>,
}

pub(crate) struct Identity {
    pub(crate) cert: CertificateDer<'static>,
    pub(crate) key: PrivateKeyDer<'static>,
}

pub(crate) fn identity() -> Result<Identity, rcgen::Error> {
    let certified = rcgen::generate_simple_self_signed(["localhost".to_owned()])?;
    Ok(Identity {
        cert: certified.cert.der().clone(),
        key: PrivateKeyDer::Pkcs8(PrivatePkcs8KeyDer::from(certified.key_pair.serialize_der())),
    })
}

impl TlsHost {
    pub(crate) async fn start(
        identity: Identity,
        versions: &[&'static rustls::SupportedProtocolVersion],
        handler: Handler,
    ) -> Result<Self, Box<dyn std::error::Error>> {
        let cert_der = identity.cert.to_vec();
        let provider = Arc::new(rustls::crypto::aws_lc_rs::default_provider());
        let config = rustls::ServerConfig::builder_with_provider(provider)
            .with_protocol_versions(versions)?
            .with_no_client_auth()
            .with_single_cert(vec![identity.cert], identity.key)?;
        let acceptor = TlsAcceptor::from(Arc::new(config));
        let listener = TcpListener::bind(("127.0.0.1", 0)).await?;
        let addr = listener.local_addr()?;
        let log: Log = Arc::new(Mutex::new(Vec::new()));
        let open = watch::Sender::new(());
        let serving = Serving {
            acceptor,
            handler,
            log: Arc::clone(&log),
            closed: open.subscribe(),
        };
        tokio::spawn(accept(listener, serving));
        Ok(Self {
            addr,
            cert_der,
            log,
            open,
        })
    }

    pub(crate) fn endpoint(&self) -> String {
        self.addr.to_string()
    }

    pub(crate) fn close_connections(&self) {
        self.open.send_replace(());
    }

    pub(crate) fn requests(&self) -> Vec<crate::http_daemon::Seen> {
        self.log
            .lock()
            .unwrap_or_else(std::sync::PoisonError::into_inner)
            .clone()
    }
}

#[derive(Clone)]
struct Serving {
    acceptor: TlsAcceptor,
    handler: Handler,
    log: Log,
    closed: watch::Receiver<()>,
}

async fn serve_tls(
    tcp: TcpStream,
    serving: Serving,
) {
    if let Ok(tls) = serving.acceptor.accept(tcp).await {
        serve_http(tls, serving.handler, serving.log).await;
    }
}

async fn serve_until_closed(
    tcp: TcpStream,
    serving: Serving,
) {
    let mut closed = serving.closed.clone();
    tokio::select! {
        () = serve_tls(tcp, serving) => {},
        _ = closed.changed() => {},
    }
}

async fn accept(
    listener: TcpListener,
    mut serving: Serving,
) {
    while let Ok((tcp, _)) = listener.accept().await {
        serving.closed.mark_unchanged();
        tokio::spawn(serve_until_closed(tcp, serving.clone()));
    }
}
