wit_bindgen::generate!({
    path: "../../../../../wit/crowbar-extension@1",
    world: "extension",
    generate_all,
});

mod faults;

use crowbar::extension::types::{ActionResult, Context, Error, ToolOutcome};
use exports::crowbar::extension::guest::{Guest, SlotItem};

const NO_PAYLOAD: &str = "null";

struct Component;

impl Guest for Component {
    fn activate(_ctx: Context) -> Result<(), String> {
        Ok(())
    }

    fn deactivate() {}

    fn migrate(_from_version: u32) -> Result<(), String> {
        Ok(())
    }

    fn on_event(_id: String, _name: String, _payload: String, _ctx: Context) -> Result<(), Error> {
        Ok(())
    }

    fn slot(_surface: String, ctxs: Vec<Context>) -> Vec<Vec<SlotItem>> {
        ctxs.iter().map(|_| Vec::new()).collect()
    }

    fn action(id: String, ctx: Context, _values: String) -> Result<ActionResult, Error> {
        faults::run(&id, &ctx)?;
        Ok(ActionResult {
            value: NO_PAYLOAD.to_string(),
            then: None,
        })
    }

    fn mcp_call(name: String, _args: String, _ctx: Context) -> Result<ToolOutcome, Error> {
        Err(Error::NotFound(name))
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
