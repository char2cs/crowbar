use std::ffi::OsString;
use std::io::{BufRead, BufReader, Error, ErrorKind};
use std::path::{Path, PathBuf};
use std::process::{Child, ChildStderr, Command, Stdio};
use std::sync::Arc;

use http::Request;
use protocol::PaneOrigin;
use transport::{HostRegistry, MemoryTokenStore, Transport};

type Built<T> = Result<T, Box<dyn std::error::Error>>;

const ANY_PORT: &str = "tcp://0.0.0.0:0";
const LISTENING: &str = "daemon: listening";
const SOCKET: &str = "address=unix://";

pub(crate) struct Daemon {
    child: Child,
    home: tempfile::TempDir,
    own: Transport,
}

impl Drop for Daemon {
    fn drop(&mut self) {
        self.child.kill().ok();
        self.child.wait().ok();
    }
}

impl Daemon {
    pub(crate) fn start(binary: OsString) -> Built<Self> {
        let home = tempfile::tempdir()?;
        let mut child = Command::new(binary)
            .args(["serve", "--host", ANY_PORT])
            .env("CROWBAR_HOME", home.path())
            .env("TMPDIR", home.path())
            .stdout(Stdio::null())
            .stderr(Stdio::piped())
            .spawn()?;
        let socket = socket_told(child.stderr.take().ok_or("the daemon has no log")?)?;
        let hosts = Arc::new(HostRegistry::in_memory());
        let own = Transport::new(
            Arc::new(socket),
            hosts,
            Arc::new(MemoryTokenStore::default()),
        );
        Ok(Self { child, home, own })
    }

    pub(crate) fn home(&self) -> &Path {
        self.home.path()
    }

    pub(crate) async fn ask(
        &self,
        method: &str,
        path: &str,
        body: serde_json::Value,
    ) -> Built<serde_json::Value> {
        let request = Request::builder()
            .method(method)
            .uri(path)
            .header("content-type", "application/json")
            .body(body.to_string().into_bytes())?;
        let answer = self.own.handle(&PaneOrigin::Core, request).await;
        let mut told: serde_json::Value = serde_json::from_slice(answer.body())?;
        if !answer.status().is_success() {
            return Err(told.to_string().into());
        }
        Ok(told.get_mut("data").map_or_default(serde_json::Value::take))
    }
}

fn socket_told(log: ChildStderr) -> std::io::Result<PathBuf> {
    let mut lines = BufReader::new(log).lines();
    let ready = lines
        .by_ref()
        .map_while(Result::ok)
        .find(|line| line.contains(LISTENING));
    std::thread::spawn(move || lines.map_while(Result::ok).for_each(drop));
    ready
        .as_deref()
        .and_then(|line| line.split_once(SOCKET))
        .and_then(|(_, rest)| rest.split(' ').next())
        .map(PathBuf::from)
        .ok_or_else(|| {
            Error::new(
                ErrorKind::NotConnected,
                "the daemon ended before it listened",
            )
        })
}
