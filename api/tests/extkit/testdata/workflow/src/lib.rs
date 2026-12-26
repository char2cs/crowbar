wit_bindgen::generate!({
    path: "../../../../wit/crowbar-extension@1",
    world: "extension",
    generate_all,
});

mod actions;
mod codec;
mod guard;
mod state;
mod task;

pub(crate) use guard::{constrain, decorate};
pub(crate) use state::{attach, host, revision, secrets, stamp};
pub(crate) use task::{board, handler, slot, survey, tasks, tools};

use crowbar::extension::migration;
use crowbar::extension::types::{ActionResult, Context, Error, ToolOutcome};
use exports::crowbar::extension::guest::{Guest, SlotItem};

struct Component;

impl Guest for Component {
    fn activate(_ctx: Context) -> Result<(), String> {
        Ok(())
    }

    fn deactivate() {}

    fn migrate(_from_version: u32) -> Result<(), String> {
        migration::handoff()
            .map(|_| ())
            .map_err(|error| codec::wire::describe(&error))
    }

    fn on_event(_id: String, name: String, payload: String, ctx: Context) -> Result<(), Error> {
        handler::on_event(&name, &payload, &ctx)
    }

    fn slot(surface: String, ctxs: Vec<Context>) -> Vec<Vec<SlotItem>> {
        slot::items(&surface, &ctxs)
    }

    fn action(id: String, ctx: Context, values: String) -> Result<ActionResult, Error> {
        actions::run(&id, &ctx, &values)
    }

    fn mcp_call(name: String, args: String, ctx: Context) -> Result<ToolOutcome, Error> {
        tools::call(&name, &args, &ctx)
    }

    fn serve(
        _iface: String,
        function: String,
        _args: String,
        _ctx: Context,
    ) -> Result<String, Error> {
        Err(Error::NotFound(function))
    }
}

export!(Component);
