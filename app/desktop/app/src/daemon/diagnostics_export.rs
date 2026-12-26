use std::path::{Path, PathBuf};
use std::time::{Duration, SystemTime};

use diagnostics::{Bundle, LogPaths};

use crate::daemon::daemon_link::DaemonLink;
use crate::daemon::diagnostics_export::dump_error::DumpError;

mod crash_files;
mod dump_error;
mod extension_dumps;

const DUMP_TIMEOUT: Duration = Duration::from_secs(10);
const DUMP_LIMIT_BYTES: usize = 8 * 1024 * 1024;
const DOWNLOADS: &str = "Downloads";

const DUMPS: &[(&str, &str)] = &[
    ("daemon-health.json", "/v1/health"),
    ("goroutine-dump.txt", "/debug/pprof/goroutine?debug=2"),
    ("heap-profile.txt", "/debug/pprof/heap?debug=1"),
];

fn destination(
    home: Option<&Path>,
    scratch: &Path,
    is_dir: impl Fn(&Path) -> bool,
) -> PathBuf {
    home.map(|home| home.join(DOWNLOADS))
        .filter(|dir| is_dir(dir))
        .unwrap_or_else(|| scratch.to_path_buf())
}

pub(crate) fn start(
    link: &DaemonLink,
    paths: LogPaths,
    now: SystemTime,
) {
    let socket = link.socket().unwrap_or_default();
    let daemon_log = link.log();
    let daemon_home = link.home();
    link.handle().spawn(async move {
        let mut bundle = Bundle::new(env!("CARGO_PKG_VERSION"));
        bundle.add_directory("app", paths.dir());
        add_daemon_log(&mut bundle, daemon_log.as_deref());
        add_from_daemon(&mut bundle, &socket, daemon_home.as_deref()).await;
        let home = std::env::var_os("HOME").map(PathBuf::from);
        let target = destination(home.as_deref(), &std::env::temp_dir(), Path::is_dir);
        match bundle.write(&target, now) {
            Ok(path) => reveal(&path),
            Err(error) => tracing::error!(%error, "the diagnostics bundle was not written"),
        }
    });
}

async fn add_from_daemon(
    bundle: &mut Bundle,
    socket: &Path,
    daemon_home: Option<&Path>,
) {
    add_dumps(bundle, socket).await;
    extension_dumps::add(bundle, socket).await;
    crash_files::add(bundle, daemon_home);
}

fn add_daemon_log(
    bundle: &mut Bundle,
    log: Option<&Path>,
) {
    let Some(log) = log else {
        bundle.add_missing("daemon.log", "the daemon was never started");
        return;
    };
    bundle.add_file("daemon.log", log);
    let mut rotated = log.as_os_str().to_owned();
    rotated.push(".1");
    bundle.add_file("daemon.log.1", Path::new(&rotated));
}

async fn add_dumps(
    bundle: &mut Bundle,
    socket: &Path,
) {
    for (name, target) in DUMPS {
        match dump(socket, target).await {
            Ok(bytes) => bundle.add_bytes(name, bytes),
            Err(error) => bundle.add_missing(name, &error.to_string()),
        }
    }
}

async fn dump(
    socket: &Path,
    target: &str,
) -> Result<Vec<u8>, DumpError> {
    let fetch = supervisor::fetch(socket, target, DUMP_LIMIT_BYTES);
    Ok(tokio::time::timeout(DUMP_TIMEOUT, fetch).await??)
}

fn reveal(path: &Path) {
    if let Err(error) = platform::reveal_in_file_manager(path) {
        tracing::warn!(%error, "the diagnostics bundle could not be shown");
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const HOME: &str = "/home/user";
    const SCRATCH: &str = "/scratch";

    struct Case {
        name: &'static str,
        home: Option<&'static str>,
        dirs: &'static [&'static str],
        expected: &'static str,
    }

    const CASES: &[Case] = &[
        Case {
            name: "downloads exists",
            home: Some(HOME),
            dirs: &["/home/user/Downloads"],
            expected: "/home/user/Downloads",
        },
        Case {
            name: "no downloads folder",
            home: Some(HOME),
            dirs: &[],
            expected: SCRATCH,
        },
        Case {
            name: "no home",
            home: None,
            dirs: &["/home/user/Downloads"],
            expected: SCRATCH,
        },
    ];

    #[test]
    fn the_bundle_goes_to_downloads_when_it_exists() {
        for case in CASES {
            let known = |dir: &Path| case.dirs.iter().any(|name| Path::new(name) == dir);
            let found = destination(case.home.map(Path::new), Path::new(SCRATCH), known);
            assert_eq!(found, Path::new(case.expected), "{}", case.name);
        }
    }

    #[test]
    fn every_dump_targets_a_daemon_path() {
        assert!(DUMPS.iter().all(|(_, target)| target.starts_with('/')));
    }

    const LISTED: &str = r#"{"data":{"extensions":[{"id":"git","version":"1","state":"idle"}]}}"#;
    const ENTRIES: [&str; 5] = [
        "daemon-health.json",
        "goroutine-dump.txt",
        "heap-profile.txt",
        "extensions.json",
        "extension-metrics.json",
    ];

    fn holds(
        archive: &[u8],
        name: &str,
    ) -> bool {
        archive
            .windows(name.len())
            .any(|window| window == name.as_bytes())
    }

    fn answer(target: &str) -> String {
        let listed = (target == "/v1/extensions").then_some(LISTED);
        let body = listed.unwrap_or(r#"{"data":{}}"#);
        let length = body.len();
        format!("HTTP/1.1 200 OK\r\ncontent-length: {length}\r\nconnection: close\r\n\r\n{body}")
    }

    #[test]
    #[ignore = "real-infra: serves a fake daemon on a unix socket in the temp dir"]
    fn the_bundle_holds_the_daemons_dumps_and_the_engines_crash_files_when_there_are_any() {
        use std::io::{BufRead, BufReader, Write};
        use std::os::unix::net::{UnixListener, UnixStream};

        fn reply(mut client: UnixStream) {
            let mut request = BufReader::new(client.try_clone().unwrap()).lines();
            let asked = request.next().unwrap().unwrap();
            request.find(|line| line.as_ref().is_ok_and(String::is_empty));
            let target = asked.split_whitespace().nth(1).unwrap_or_default();
            client.write_all(answer(target).as_bytes()).unwrap();
        }
        let dir = std::env::temp_dir().join(format!("crowbar-bundle-{}", std::process::id()));
        let broker = dir.join("run/broker");
        std::fs::create_dir_all(&broker).unwrap();
        let socket = dir.join("d.sock");
        let listener = UnixListener::bind(&socket).unwrap();
        std::thread::spawn(move || listener.incoming().flatten().for_each(reply));
        let runtime = tokio::runtime::Builder::new_current_thread()
            .enable_all()
            .build()
            .unwrap();
        let exported = || {
            let mut bundle = Bundle::new("test");
            runtime.block_on(add_from_daemon(&mut bundle, &socket, Some(&dir)));
            std::fs::read(bundle.write(&dir, SystemTime::UNIX_EPOCH).unwrap()).unwrap()
        };
        let calm = exported();
        std::fs::write(broker.join("engine.crash"), "panic").unwrap();
        std::fs::write(broker.join("engine.crash.prev"), "panic").unwrap();
        for (archive, expected) in [(calm, false), (exported(), true)] {
            assert_eq!(ENTRIES.map(|name| holds(&archive, name)), [true; 5]);
            assert_eq!(holds(&archive, "engine.crash.prev"), expected);
        }
        std::fs::remove_dir_all(&dir).unwrap();
    }
}
