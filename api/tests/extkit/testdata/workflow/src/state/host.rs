use crate::crowbar::extension::fs::{self, Depth};
use crate::crowbar::extension::net::{self, Request};
use crate::crowbar::extension::process::{self, Command};
use crate::crowbar::extension::types::{ActionResult, Context, Error};
use crate::codec::keys::{
    FETCH_URL, PROBE_BYTES, PROBE_PROGRAM, PROBE_TIMEOUT_MS, READ_LIMIT, SURVEY_DIR, SURVEY_FILE,
    SURVEY_MOVED,
};
use crate::codec::wire::{done, outcomes, report};

pub fn files(ctx: &Context) -> Result<ActionResult, Error> {
    let dir = format!("{}/{SURVEY_DIR}", ctx.space_root);
    let file = format!("{dir}/{SURVEY_FILE}");
    let moved = format!("{dir}/{SURVEY_MOVED}");
    let steps = vec![
        report("fs.mkdir", fs::mkdir(&dir)),
        report("fs.write", fs::write(&file, PROBE_BYTES)),
        report("fs.read", fs::read(&file, 0, READ_LIMIT)),
        report("fs.list", fs::list(&dir)),
        report("fs.stat", fs::stat(&file)),
        report("fs.rename", fs::rename(&file, &moved)),
        report("fs.remove", fs::remove(&dir, Depth::Tree)),
    ];
    done(outcomes(&steps), None)
}

pub fn network() -> Result<ActionResult, Error> {
    let request = Request {
        method: "GET".to_string(),
        url: FETCH_URL.to_string(),
        headers: Vec::new(),
        body: None,
        timeout_ms: Some(PROBE_TIMEOUT_MS),
    };
    done(outcomes(&[report("net.fetch", net::fetch(&request))]), None)
}

pub fn program(ctx: &Context) -> Result<ActionResult, Error> {
    let command = Command {
        template: PROBE_PROGRAM.to_string(),
        args: vec!["probe".to_string()],
        cwd: ctx.space_root.clone(),
        env: Vec::new(),
        stdin: None,
        timeout_ms: Some(PROBE_TIMEOUT_MS),
    };
    let child = process::run(&command)?;
    let steps = vec![
        report("child.read", child.read()),
        report("child.wait", child.wait()),
    ];
    child.kill();
    done(outcomes(&steps), None)
}
