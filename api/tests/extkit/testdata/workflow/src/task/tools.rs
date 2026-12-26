use crate::crowbar::extension::types::{Context, Error, ToolOutcome};
use crate::tasks;
use crate::codec::wire::{require, string_field, text};

pub fn call(name: &str, args: &str, ctx: &Context) -> Result<ToolOutcome, Error> {
    match name {
        "add_task" => {
            require(string_field(args, "title"), "title")?;
            let total = tasks::add(ctx)?;
            Ok(ToolOutcome::Done(text(total.to_string())))
        }
        "wait_task" => Ok(ToolOutcome::Pending(tasks::wait())),
        other => Err(Error::NotFound(other.to_string())),
    }
}
