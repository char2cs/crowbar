use std::io;

use tokio::runtime::Handle;
use tokio::signal::unix::{Signal, SignalKind, signal};

pub(crate) fn termination_signals(runtime: &Handle) -> io::Result<async_channel::Receiver<()>> {
    let _entered = runtime.enter();
    let (ask, asked) = async_channel::bounded(1);
    for kind in [SignalKind::terminate(), SignalKind::interrupt()] {
        runtime.spawn(relay(signal(kind)?, ask.clone()));
    }
    Ok(asked)
}

async fn relay(
    mut heard: Signal,
    ask: async_channel::Sender<()>,
) {
    if heard.recv().await.is_some() {
        pass_on(&ask).await;
    }
}

async fn pass_on(ask: &async_channel::Sender<()>) {
    if ask.send(()).await.is_err() {
        tracing::debug!("the app is already on its way out");
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    #[ignore = "real-infra: sends real termination signals to this test process"]
    fn each_termination_signal_asks_the_app_to_quit() {
        let runtime = tokio::runtime::Builder::new_multi_thread()
            .worker_threads(1)
            .enable_all()
            .build()
            .unwrap();
        for name in ["-TERM", "-INT"] {
            let asked = termination_signals(runtime.handle()).unwrap();
            let own = std::process::id().to_string();
            let sent = std::process::Command::new("kill")
                .args([name, &own])
                .status();
            assert!(sent.unwrap().success(), "{name}");
            assert_eq!(asked.recv_blocking(), Ok(()), "{name}");
        }
    }
}
