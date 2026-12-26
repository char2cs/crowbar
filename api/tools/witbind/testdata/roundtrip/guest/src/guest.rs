use crate::check::{Mismatch, check, failure};
use crate::crowbar::extension::types::{ActionResult, Context, Error, SlotItem, ToolOutcome};
use crate::exports::crowbar::extension::guest::Guest;
use crate::fixture::{action, context, error, slot, tool};
use crate::scenario;

const MIGRATE_FROM: u32 = 7;
const SERVE_IFACE: &str = "roundtrip";

pub struct Roundtrip;

fn verify_context(got: Context) -> Result<(), Error> {
    check("context", got, context::full()).map_err(failure)
}

fn verify<T: PartialEq>(label: &'static str, got: T, want: T) -> Result<(), Error> {
    check(label, got, want).map_err(failure)
}

impl Guest for Roundtrip {
    fn activate(ctx: Context) -> Result<(), String> {
        check("context", ctx, context::full()).map_err(|Mismatch(label)| label.to_string())
    }

    fn deactivate() {}

    fn migrate(from_version: u32) -> Result<(), String> {
        check("migrate", from_version, MIGRATE_FROM).map_err(|Mismatch(label)| label.to_string())
    }

    fn on_event(id: String, name: String, payload: String, ctx: Context) -> Result<(), Error> {
        verify("on-event.name", name, "event".to_string())?;
        verify("on-event.payload", payload, "{\"p\":1}".to_string())?;
        verify_context(ctx)?;
        error::for_id(&id).map_or(Ok(()), Err)
    }

    fn slot(surface: String, ctxs: Vec<Context>) -> Vec<Vec<SlotItem>> {
        match check(
            "slot.args",
            (surface, ctxs),
            ("surface".to_string(), context::all()),
        ) {
            Ok(()) => slot::items(),
            Err(_) => Vec::new(),
        }
    }

    fn action(id: String, ctx: Context, values: String) -> Result<ActionResult, Error> {
        verify_context(ctx)?;
        verify("action.values", values, "{\"v\":1}".to_string())?;
        action::for_id(&id).ok_or(Error::NotFound(id))
    }

    fn mcp_call(name: String, args: String, ctx: Context) -> Result<ToolOutcome, Error> {
        verify("mcp-call.args", args, "{\"a\":1}".to_string())?;
        verify_context(ctx)?;
        match (tool::outcome_for(&name), error::for_id(&name)) {
            (Some(outcome), _) => Ok(outcome),
            (None, Some(failure)) => Err(failure),
            (None, None) => Err(Error::NotFound(name)),
        }
    }

    fn serve(iface: String, function: String, args: String, ctx: Context) -> Result<String, Error> {
        verify("serve.iface", iface, SERVE_IFACE.to_string())?;
        verify("serve.args", args, "[]".to_string())?;
        verify_context(ctx)?;
        if function == scenario::TRAP {
            unimplemented!();
        }
        scenario::run(&function)
            .ok_or(Error::NotFound(function))?
            .map(|()| "\"done\"".to_string())
            .map_err(failure)
    }
}
