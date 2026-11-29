#[path = "support/real_infra/journal_lines.rs"]
mod journal_lines;
#[path = "support/real_infra/late_launch.rs"]
mod late_launch;
#[path = "support/real_infra/leftover.rs"]
mod leftover;
#[path = "../src/test_support/script.rs"]
mod script;
#[path = "support/real_infra/daemon.rs"]
mod support;

use late_launch::{heard_until, launch_until_startup_is_spent, probing};
use leftover::{Leftover, claim_of, quick, ready_pid};
use rustix::process::{Pid, Signal, kill_process};
use std::os::unix::process::ExitStatusExt;
use std::path::{Path, PathBuf};
use std::process::Command;
use std::sync::Arc;
use std::time::Duration;
use supervisor::{Config, DaemonEvent, DaemonPaths, Error, HaltedStep, Supervisor, Timings};
use support::{config, fast_timings, next_matching};
use tokio::sync::broadcast::Receiver;

type TestResult = Result<(), Box<dyn std::error::Error>>;

fn is_ready(e: &DaemonEvent) -> bool {
    matches!(e, DaemonEvent::Ready { .. })
}

#[tokio::test]
#[ignore = "real-infra: supervises a real fake_daemon child process over a real unix socket"]
async fn a_healthy_daemon_goes_starting_then_ready_and_stops_gracefully() -> TestResult {
    let (cfg, _home) = config("ok", fast_timings())?;
    let (socket, log) = (cfg.paths.socket.clone(), cfg.paths.log.clone());
    let supervisor = Supervisor::start(cfg);
    let mut events = supervisor.events();
    let ready = next_matching(&mut events, is_ready).await?;
    assert!(matches!(ready, DaemonEvent::Ready { pid: Some(_) }));
    assert!(socket.exists());
    assert!(matches!(
        supervisor.restart().await,
        Err(Error::AlreadyRunning)
    ));
    let mut stopped = supervisor.events();
    supervisor.stop().await;
    assert_eq!(
        next_matching(&mut stopped, |e| *e == DaemonEvent::Stopped).await?,
        DaemonEvent::Stopped
    );
    let text = std::fs::read_to_string(log).expect("log written");
    assert!(
        text.contains("=== daemon spawned")
            && text.contains("=== daemon terminated")
            && text.contains("SIGTERM"),
        "{text}"
    );
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: supervises a real fake_daemon child process over a real unix socket"]
async fn a_daemon_that_halts_is_reported_and_not_respawned_until_asked() -> TestResult {
    let (cfg, _home) = config("halted", fast_timings())?;
    let supervisor = Supervisor::start(cfg);
    let mut events = supervisor.events();
    let halted = next_matching(&mut events, |e| matches!(e, DaemonEvent::Halted { .. })).await?;
    let DaemonEvent::Halted { detail } = halted else {
        unreachable!("filtered to Halted");
    };
    assert_eq!(
        (detail.reason(), detail.message()),
        (Some("layout_newer"), "layout too new")
    );
    supervisor
        .restart()
        .await
        .expect("restart accepted while halted");
    next_matching(&mut events, |e| *e == DaemonEvent::Restarted).await?;
    supervisor.stop().await;
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: supervises a real fake_daemon child process over a real unix socket"]
async fn a_crash_loop_backs_off_then_gives_up_with_a_report_and_a_manual_restart_gets_a_fresh_budget()
-> TestResult {
    let (cfg, _home) = config("crash", fast_timings())?;
    let supervisor = Supervisor::start(cfg);
    let mut events = supervisor.events();
    for attempt in 1..=3 {
        let event =
            next_matching(&mut events, |e| matches!(e, DaemonEvent::Recovering { .. })).await?;
        assert!(
            matches!(event, DaemonEvent::Recovering { attempt: a, .. } if a == attempt),
            "{event:?}"
        );
    }
    let DaemonEvent::GaveUp { report } =
        next_matching(&mut events, |e| matches!(e, DaemonEvent::GaveUp { .. })).await?
    else {
        unreachable!("filtered to GaveUp");
    };
    assert!(report.contains("exited 4 times"), "{report}");
    assert!(report.starts_with("Crowbar 1.2.3-test on "), "{report}");
    supervisor
        .restart()
        .await
        .expect("restart accepted after giving up");
    let again = next_matching(&mut events, |e| matches!(e, DaemonEvent::Recovering { .. })).await?;
    assert!(
        matches!(again, DaemonEvent::Recovering { attempt: 1, .. }),
        "{again:?}"
    );
    supervisor.stop().await;
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: supervises a real fake_daemon child process over a real unix socket"]
async fn a_daemon_that_dies_after_becoming_ready_is_recovered_and_comes_back() -> TestResult {
    let (cfg, _home) = config("ok", fast_timings())?;
    let supervisor = Supervisor::start(cfg);
    let mut events = supervisor.events();
    let DaemonEvent::Ready { pid: Some(pid) } = next_matching(&mut events, is_ready).await? else {
        return Err("ready without a pid".into());
    };
    let daemon = Pid::from_raw(pid.try_into()?).ok_or("ready with pid zero")?;
    kill_process(daemon, Signal::KILL)?;
    next_matching(&mut events, |e| matches!(e, DaemonEvent::Recovering { .. })).await?;
    next_matching(&mut events, is_ready).await?;
    supervisor.stop().await;
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: supervises a real fake_daemon child process over a real unix socket"]
async fn a_launch_that_cannot_run_or_exits_is_charged_with_the_reason_named() -> TestResult {
    let cases = [
        (
            "missing binary",
            "ok",
            Some("/definitely/not/crowbar-api"),
            "cannot run",
        ),
        ("exits at once", "crash", None, "daemon terminated"),
    ];
    for (name, mode, binary, reason) in cases {
        let (mut cfg, _home) = config(mode, fast_timings())?;
        cfg.binary = binary.map_or(cfg.binary, PathBuf::from);
        let supervisor = Supervisor::start(cfg);
        let mut events = supervisor.events();
        let recovering = |e: &DaemonEvent| matches!(e, DaemonEvent::Recovering { .. });
        let event = next_matching(&mut events, recovering).await?;
        supervisor.stop().await;
        assert!(
            matches!(&event, DaemonEvent::Recovering { attempt: 1, reason: said, .. } if said.contains(reason)),
            "{name}: {event:?}"
        );
    }
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: supervises a real fake_daemon child process over a real unix socket"]
async fn a_daemon_that_ignores_sigterm_is_killed_once_the_grace_runs_out() -> TestResult {
    let timings = Timings {
        sigterm_grace: Duration::from_millis(200),
        ..fast_timings()
    };
    let (cfg, _home) = config("deaf", timings)?;
    let log = cfg.paths.log.clone();
    let supervisor = Supervisor::start(cfg);
    let mut events = supervisor.events();
    next_matching(&mut events, is_ready).await?;
    tokio::time::timeout(Duration::from_secs(30), supervisor.stop())
        .await
        .expect("stop returned");
    let text = std::fs::read_to_string(log).expect("log written");
    assert!(text.contains("SIGKILL"), "{text}");
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: supervises a real fake_daemon child process over a real unix socket"]
async fn the_watchdog_kills_a_daemon_that_stops_answering_and_it_is_recovered() -> TestResult {
    let timings = Timings {
        watchdog_interval: Duration::from_millis(20),
        probe_timeout: Duration::from_millis(300),
        grace_probe_timeout: Duration::from_millis(300),
        failure_threshold: 2,
        dump_timeout: Duration::from_millis(100),
        sigquit_grace: Duration::from_secs(5),
        ..fast_timings()
    };
    let (cfg, _home) = config("stall", timings)?;
    let supervisor = Supervisor::start(cfg);
    let mut events = supervisor.events();
    next_matching(&mut events, is_ready).await?;
    next_matching(&mut events, |e| *e == DaemonEvent::Unhealthy).await?;
    next_matching(&mut events, |e| matches!(e, DaemonEvent::Recovering { .. })).await?;
    supervisor.stop().await;
    Ok(())
}

type Step = (String, u32, u32);

async fn heard_until_ready(
    events: &mut Receiver<DaemonEvent>
) -> Result<Vec<DaemonEvent>, Box<dyn std::error::Error>> {
    let mut heard = Vec::new();
    while !heard.last().is_some_and(is_ready) {
        heard.push(next_matching(events, |_| true).await?);
    }
    Ok(heard)
}

#[tokio::test]
#[ignore = "real-infra: supervises a real fake_daemon child process over a real unix socket"]
async fn a_migrating_daemon_is_reported_step_by_step_and_then_ready() -> TestResult {
    let (cfg, _home) = config("steps", fast_timings())?;
    let supervisor = Supervisor::start(cfg);
    let mut events = supervisor.events();
    let heard = heard_until_ready(&mut events).await?;
    supervisor.stop().await;
    let steps: Vec<Option<Step>> = heard
        .iter()
        .filter_map(|event| match event {
            DaemonEvent::Migrating { progress } => Some(
                progress
                    .as_ref()
                    .map(|p| (p.step().to_owned(), p.index(), p.total())),
            ),
            _ => None,
        })
        .collect();
    assert_eq!(
        steps,
        [
            None,
            Some(("first".into(), 1, 2)),
            Some(("second".into(), 2, 2))
        ],
        "{heard:?}"
    );
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: supervises a real fake_daemon child process over a real unix socket"]
async fn a_daemon_that_prints_bytes_that_are_not_utf8_never_wedges_on_a_full_pipe() -> TestResult {
    let (cfg, _home) = config("noisy", fast_timings())?;
    let log = cfg.paths.log.clone();
    let supervisor = Supervisor::start(cfg);
    let mut events = supervisor.events();
    next_matching(&mut events, is_ready).await?;
    supervisor.stop().await;
    let text = std::fs::read_to_string(log).expect("log written");
    assert!(
        text.contains("[err] \u{fffd}"),
        "the noise was logged lossily"
    );
    assert!(
        text.len() < 8 * (1 << 20),
        "and not unboundedly: {} bytes",
        text.len()
    );
    Ok(())
}

const USAGE_EXIT: i32 = 64;
const UPGRADE_STEP: u32 = 6;
const UPGRADE_POSITION: (u32, u32) = (2, 5);
const UPGRADE_FAILURE: &str = r#"migration step 6 "chat-ledger" failed: no space left on device"#;

#[tokio::test]
#[ignore = "real-infra: runs the real fake_daemon binary as the app does"]
async fn the_fake_daemon_answers_the_paths_query_the_app_makes() -> TestResult {
    let home = tempfile::tempdir()?;
    let binary = Path::new(env!("CARGO_BIN_EXE_fake_daemon"));
    let paths = DaemonPaths::resolve(binary, Some(home.path())).await?;
    assert_eq!(paths.socket, home.path().join("d.sock"));
    assert_eq!(paths.log, home.path().join("logs").join("daemon.log"));
    let mut homeless = Command::new(binary);
    let refused = homeless.arg("paths").env_remove("CROWBAR_HOME").output()?;
    assert_eq!(refused.status.code(), Some(USAGE_EXIT), "{refused:?}");
    assert!(refused.stdout.is_empty(), "no home is made up: {refused:?}");
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: supervises a real fake_daemon child process over a real unix socket"]
async fn a_failed_upgrade_reports_its_step_and_then_halts_on_it() -> TestResult {
    let (cfg, home) = config("upgrade-halt", fast_timings())?;
    let supervisor = Supervisor::start(cfg);
    let mut events = supervisor.events();
    let upgrading = |e: &DaemonEvent| matches!(e, DaemonEvent::Migrating { progress: Some(_) });
    let DaemonEvent::Migrating { progress: Some(at) } =
        next_matching(&mut events, upgrading).await?
    else {
        unreachable!("filtered to Migrating");
    };
    assert_eq!(at.number(), UPGRADE_STEP);
    assert_eq!((at.index(), at.total()), UPGRADE_POSITION);
    let halted = |e: &DaemonEvent| matches!(e, DaemonEvent::Halted { .. });
    let DaemonEvent::Halted { detail } = next_matching(&mut events, halted).await? else {
        unreachable!("filtered to Halted");
    };
    supervisor.stop().await;
    assert_eq!(detail.step().map(HaltedStep::number), Some(UPGRADE_STEP));
    let backup = home.path().join("backups").join("fake");
    let message = format!(
        "{UPGRADE_FAILURE} (your data from before this migration is backed up in {})",
        backup.display()
    );
    assert_eq!(
        (detail.reason(), detail.message()),
        (Some("step_failed"), message.as_str())
    );
    assert_eq!(detail.backup().map(Path::new), Some(backup.as_path()));
    Ok(())
}

const NEVER_KILLED: u32 = 1000;
const KILLED_AFTER: u32 = 2;

#[derive(Debug, Clone, Copy)]
enum HeardBy {
    Shell,
    Watchdog,
}

fn tell(
    heard_by: HeardBy,
    supervisor: &Supervisor,
) {
    if matches!(heard_by, HeardBy::Watchdog) {
        return;
    }
    supervisor.heard_answer();
}

fn charged(event: &DaemonEvent) -> bool {
    matches!(
        event,
        DaemonEvent::Recovering { .. } | DaemonEvent::Restarted
    )
}

#[tokio::test]
#[ignore = "real-infra: supervises a real fake_daemon child process over a real unix socket"]
async fn a_late_answer_makes_the_launch_ready_without_a_respawn() -> TestResult {
    let cases = [
        (HeardBy::Shell, fast_timings()),
        (HeardBy::Watchdog, probing(NEVER_KILLED)),
    ];
    for (heard_by, timings) in cases {
        let mut launch = launch_until_startup_is_spent(timings).await?;
        launch.let_serve().await?;
        tell(heard_by, &launch.supervisor);
        let ready = |e: &DaemonEvent| matches!(e, DaemonEvent::Ready { pid: Some(_) });
        let heard = heard_until(&mut launch.events, ready).await?;
        launch.supervisor.stop().await;
        assert!(!heard.iter().any(charged), "{heard_by:?}: {heard:?}");
    }
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: supervises a real fake_daemon child process over a real unix socket"]
async fn a_launch_that_never_serves_is_killed_by_the_watchdog_and_charged_once() -> TestResult {
    let mut launch = launch_until_startup_is_spent(probing(KILLED_AFTER)).await?;
    let recovering = |e: &DaemonEvent| matches!(e, DaemonEvent::Recovering { .. });
    let heard = heard_until(&mut launch.events, recovering).await?;
    launch.supervisor.stop().await;
    let tail: Vec<_> = heard
        .iter()
        .skip_while(|e| **e != DaemonEvent::Unhealthy)
        .collect();
    assert!(
        matches!(
            tail.as_slice(),
            [
                DaemonEvent::Unhealthy,
                DaemonEvent::Recovering { attempt: 1, .. }
            ]
        ),
        "{heard:?}"
    );
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: replaces a real leftover fake_daemon process over a real unix socket"]
async fn a_leftover_backend_of_this_home_is_ended_and_replaced() -> TestResult {
    let cases = [
        ("ok", Signal::TERM),
        ("deaf", Signal::KILL),
        ("wedge", Signal::TERM),
        ("migrating", Signal::TERM),
    ];
    for case in cases {
        replaced(case).await?;
    }
    Ok(())
}

async fn replaced((mode, ended_by): (&str, Signal)) -> TestResult {
    let (old, _home) = config(mode, quick())?;
    let mut leftover = Leftover::serving(&old).await?;
    let (next, _kept) = config("ok", quick())?;
    let old = Config {
        binary: next.binary,
        ..old
    };
    let claim = claim_of(&old);
    let supervisor = Supervisor::take_over(old, &claim).await;
    let ended = leftover.ended()?.and_then(|status| status.signal());
    assert_eq!(ended, Some(ended_by.as_raw()), "{mode}");
    let pid = ready_pid(&supervisor).await?;
    assert_ne!(pid, Some(leftover.pid()), "{mode}");
    supervisor.stop().await;
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: replaces a real leftover fake_daemon whose home path is not ASCII"]
async fn a_leftover_is_recognised_under_a_home_with_spaces_and_accents() -> TestResult {
    let (mut cfg, home) = config("ok", quick())?;
    let folder = home.path().join("Mateo Peña");
    std::fs::create_dir(&folder)?;
    cfg.paths.socket = folder.join("d.sock");
    let mut leftover = Leftover::serving(&cfg).await?;
    let claim = claim_of(&cfg);
    let supervisor = Supervisor::take_over(cfg, &claim).await;
    assert!(!leftover.running()?, "the leftover was ended");
    supervisor.stop().await;
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: runs a real fake_daemon the app did not start"]
async fn a_backend_no_app_started_is_left_running() -> TestResult {
    let (cfg, _home) = config("ok", quick())?;
    let host = format!("unix://{}", cfg.paths.socket.display());
    let mut served = Leftover::started(&cfg, &["serve", "--host", &host, "--by-hand"]).await?;
    let claim = claim_of(&cfg);
    let supervisor = Supervisor::take_over(cfg, &claim).await;
    assert!(served.running()?);
    supervisor.stop().await;
    assert!(served.running()?, "nor does quitting end it");
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: runs a real fake_daemon under a parent that is still alive"]
async fn a_backend_whose_parent_is_still_running_is_left_alone() -> TestResult {
    let (cfg, _home) = config("ok", quick())?;
    let _owned = Leftover::owned_by_a_running_parent(&cfg).await?;
    let claim = claim_of(&cfg);
    let socket = cfg.paths.socket.clone();
    let supervisor = Supervisor::take_over(cfg, &claim).await;
    assert!(ready_pid(&supervisor).await.is_err(), "it still serves");
    supervisor.stop().await;
    assert!(std::os::unix::net::UnixStream::connect(socket).is_ok());
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: runs two supervisors over one real home"]
async fn a_second_instance_of_a_home_never_ends_the_first_ones_backend() -> TestResult {
    let (cfg, _home) = config("ok", quick())?;
    let claim = claim_of(&cfg);
    let first = Supervisor::take_over(cfg.clone(), &claim).await;
    let mine = ready_pid(&first).await?;
    let second = Supervisor::take_over(cfg.clone(), &claim).await;
    let mut events = second.events();
    next_matching(&mut events, |e| matches!(e, DaemonEvent::GaveUp { .. })).await?;
    assert!(matches!(*first.current().borrow(), DaemonEvent::Ready { pid } if pid == mine));
    first.stop().await;
    drop(first);
    second.restart().await?;
    let theirs = next_matching(&mut events, is_ready).await?;
    let third = Supervisor::take_over(cfg, &claim).await;
    assert!(ready_pid(&third).await.is_err(), "the second one's is left");
    assert_eq!(*second.current().borrow(), theirs);
    third.stop().await;
    second.stop().await;
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: runs a real fake_daemon child process over a real unix socket"]
async fn stopping_ends_the_backend_even_while_something_else_holds_the_supervisor() -> TestResult {
    let (cfg, _home) = config("ok", quick())?;
    let socket = cfg.paths.socket.clone();
    let claim = claim_of(&cfg);
    let supervisor = Arc::new(Supervisor::take_over(cfg.clone(), &claim).await);
    let _held = Arc::clone(&supervisor);
    next_matching(&mut supervisor.events(), is_ready).await?;
    supervisor.stop().await;
    assert!(std::os::unix::net::UnixStream::connect(socket).is_err());
    Ok(())
}
