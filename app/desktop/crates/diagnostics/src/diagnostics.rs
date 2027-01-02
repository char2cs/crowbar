use std::panic::{self, PanicHookInfo};
use std::path::Path;
use std::sync::Arc;

use tracing_subscriber::EnvFilter;

use crate::error::Error;
use crate::logging::CrashReport;
use crate::logging::DiskLogStore;
use crate::logging::LogPaths;
use crate::logging::LogSink;
use crate::logging::Outlet;
use crate::logging::RotatingLog;
use crate::logging::adapters::system_clock;
use crate::report::adapters::DiskFiles;

const MAX_LOG_BYTES: u64 = 5 * 1_048_576;
const KEPT_GENERATIONS: u32 = 3;
const DEFAULT_FILTER: &str = "info";

pub fn start(
    paths: &LogPaths,
    version: &str,
) -> Result<(), Error> {
    let store = Arc::new(DiskLogStore::default());
    let limits = (MAX_LOG_BYTES, KEPT_GENERATIONS);
    let file = RotatingLog::open(store, &paths.current(), limits)
        .map_err(|source| log_error(paths.dir(), source))?;
    let filter =
        EnvFilter::try_from_default_env().unwrap_or_else(|_| EnvFilter::new(DEFAULT_FILTER));
    tracing_subscriber::fmt()
        .with_env_filter(filter)
        .with_ansi(false)
        .with_writer(LogSink::new([
            Outlet::new(file),
            Outlet::new(std::io::stderr()),
        ]))
        .try_init()
        .map_err(Error::AlreadyInstalled)?;
    install_crash_hook(paths.dir(), version);
    Ok(())
}

fn log_error(
    dir: &Path,
    source: std::io::Error,
) -> Error {
    Error::LogFile {
        dir: dir.to_path_buf(),
        source,
    }
}

fn install_crash_hook(
    dir: &Path,
    version: &str,
) {
    let dir = dir.to_path_buf();
    let version = version.to_owned();
    let previous = panic::take_hook();
    panic::set_hook(Box::new(move |info| {
        record_panic(&report_for(info, &version), &dir);
        previous(info);
    }));
}

fn record_panic(
    report: &CrashReport,
    dir: &Path,
) {
    match report.write(&DiskFiles::default(), dir, system_clock::now()) {
        Ok(path) => log_panic_reported(&path),
        Err(error) => log_panic_unreported(&error),
    }
}

fn log_panic_reported(path: &Path) {
    tracing::error!(report = %path.display(), "the shell panicked");
}

fn log_panic_unreported(error: &std::io::Error) {
    tracing::error!(%error, "the shell panicked and the report could not be written");
}

fn report_for(
    info: &PanicHookInfo<'_>,
    version: &str,
) -> CrashReport {
    let message = info
        .payload()
        .downcast_ref::<&str>()
        .map(|text| (*text).to_owned())
        .or_else(|| info.payload().downcast_ref::<String>().cloned())
        .unwrap_or_else(|| "non-text panic payload".to_owned());
    CrashReport {
        version: version.to_owned(),
        message,
        location: info
            .location()
            .map_or_else(|| "unknown".to_owned(), ToString::to_string),
        backtrace: std::backtrace::Backtrace::force_capture().to_string(),
    }
}

#[cfg(test)]
mod tests {
    use std::io::Read;
    use std::process::{Command, Stdio};

    use super::*;

    const SECOND_PROCESS: &str = "CROWBAR_CLOSED_STDERR";
    const THIS_TEST: &str = "diagnostics::tests::a_closed_stderr_stops_neither_the_app_nor_its_log";

    #[test]
    fn a_log_file_error_names_the_directory() {
        let error = log_error(
            Path::new("/data/logs"),
            std::io::Error::from(std::io::ErrorKind::PermissionDenied),
        );
        assert!(error.to_string().contains("/data/logs"), "{error}");
    }

    fn say_and_panic(dir: &Path) {
        std::io::stdin()
            .read_to_end(&mut Vec::new())
            .expect("the start");
        start(&LogPaths::in_data_dir(dir), "test").expect("a log");
        say("before the panic");
        assert!(std::thread::spawn(|| panic!("on purpose")).join().is_err());
        say("after the panic");
    }

    fn say(words: &str) {
        tracing::info!("{words}");
    }

    #[test]
    #[ignore = "real-infra: a second process whose stderr is closed"]
    fn a_closed_stderr_stops_neither_the_app_nor_its_log() {
        if let Some(dir) = std::env::var_os(SECOND_PROCESS) {
            return say_and_panic(Path::new(&dir));
        }
        let dir = tempfile::tempdir().expect("a directory");
        let mut child = Command::new(std::env::current_exe().expect("this test"))
            .args(["--exact", THIS_TEST, "--include-ignored", "--nocapture"])
            .env(SECOND_PROCESS, dir.path())
            .stdin(Stdio::piped())
            .stdout(Stdio::null())
            .stderr(Stdio::piped())
            .spawn()
            .expect("a second process");
        drop(child.stderr.take());
        drop(child.stdin.take());
        let ended = child.wait().expect("an end");
        assert!(ended.success(), "{ended}");
        let log = LogPaths::in_data_dir(dir.path()).current();
        let log = std::fs::read_to_string(log).expect("a log");
        for said in ["before the panic", "the shell panicked", "after the panic"] {
            assert!(log.contains(said), "{said} is missing from {log}");
        }
    }
}
