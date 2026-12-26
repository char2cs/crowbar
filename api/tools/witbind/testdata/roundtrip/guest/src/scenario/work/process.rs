use crate::check::{Mismatch, Outcome, check};
use crate::crowbar::extension::process::{self, Chunk, Command};

pub fn run() -> Outcome {
    let command = Command {
        template: "git".into(),
        args: vec!["status".into(), "-s".into()],
        cwd: "/cwd".into(),
        env: vec![("A".into(), "B".into())],
        stdin: Some(vec![1, 2]),
        timeout_ms: Some(1000),
    };
    let child = process::run(&command).map_err(|_| Mismatch("process.run"))?;
    check(
        "process.read-stdout",
        child.read(),
        Ok(Some(Chunk::Stdout(vec![1]))),
    )?;
    check(
        "process.read-stderr",
        child.read(),
        Ok(Some(Chunk::Stderr(vec![2, 3]))),
    )?;
    check("process.read-end", child.read(), Ok(None))?;
    check("process.wait", child.wait(), Ok(-3))?;
    child.kill();
    Ok(())
}
