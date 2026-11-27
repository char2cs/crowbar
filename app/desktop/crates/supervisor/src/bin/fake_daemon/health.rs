use std::path::Path;

pub(crate) const REQUEST: &str = "GET /v0/health ";

const OK: &str = r#"{"success":true,"data":{"status":"ok","pid":PID}}"#;
const MIGRATING: &str = r#"{"success":true,"data":{"status":"migrating"}}"#;
const STARTING: &str = r#"{"success":true,"data":{"status":"migrating","detail":null}}"#;
const STEP_ONE: &str = r#"{"success":true,"data":{"status":"migrating","detail":{"phase":"pre-open","step":{"number":1,"name":"first"},"index":1,"total":2}}}"#;
const STEP_TWO: &str = r#"{"success":true,"data":{"status":"migrating","detail":{"phase":"pre-open","step":{"number":2,"name":"second"},"index":2,"total":2}}}"#;
const HALTED: &str = r#"{"success":true,"data":{"status":"halted","detail":{"reason":"layout_newer","message":"layout too new"}}}"#;
const UPGRADING: &str = r#"{"success":true,"data":{"status":"migrating","detail":{"phase":"pre-open","step":{"number":6,"name":"chat-ledger"},"index":2,"total":5}}}"#;
const UPGRADE_FAILED: &str = r#"{"success":true,"data":{"status":"halted","detail":{"reason":"step_failed","message":MESSAGE,"step":{"number":6,"name":"chat-ledger"},"backup":BACKUP}}}"#;
const STEPS: &str = "steps";
const UPGRADE_HALT: &str = "upgrade-halt";
const THIRD_REQUEST: u32 = 3;

fn upgrade_failed(socket: &str) -> String {
    let folder = Path::new(socket).with_file_name("backups").join("fake");
    let backup = folder.display().to_string();
    let message = format!(
        r#"migration step 6 "chat-ledger" failed: no space left on device (your data from before this migration is backed up in {backup})"#
    );
    let quoted = |text: String| serde_json::Value::from(text).to_string();
    UPGRADE_FAILED
        .replace("MESSAGE", &quoted(message))
        .replace("BACKUP", &quoted(backup))
}

pub(crate) fn body(
    mode: &str,
    asked: u32,
    socket: &str,
) -> String {
    match (mode, asked) {
        ("migrating", _) => MIGRATING.to_owned(),
        ("halted", _) => HALTED.to_owned(),
        (STEPS, 1) => STARTING.to_owned(),
        (STEPS, 2) => STEP_ONE.to_owned(),
        (STEPS, THIRD_REQUEST) => STEP_TWO.to_owned(),
        ("upgrading", _) | (UPGRADE_HALT, 1) => UPGRADING.to_owned(),
        (UPGRADE_HALT, _) => upgrade_failed(socket),
        _ => OK.replace("PID", &std::process::id().to_string()),
    }
}
