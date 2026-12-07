use crate::check::{Mismatch, Outcome, check};
use crate::crowbar::extension::operations::{self, Outcome as Finish};

pub fn run() -> Outcome {
    finish_with("1", Finish::Succeeded(Some("r".into())))?;
    finish_with("2", Finish::Succeeded(None))?;
    finish_with("3", Finish::Failed("bad".into()))
}

fn finish_with(label: &'static str, outcome: Finish) -> Outcome {
    let operation = operations::start("kind", "label", Some("fk"), None)
        .map_err(|_| Mismatch("operations.start"))?;
    check("operations.id", operation.id(), format!("op-{label}"))?;
    operation.save_state("{\"s\":1}");
    operation.progress(Some(50), "half");
    operation.progress(None, "unknown");
    check("operations.cancelled", operation.cancelled(), true)?;
    check("operations.finish", operation.finish(&outcome), Ok(()))
}
