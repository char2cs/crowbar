wit_bindgen::generate!({
    path: "../../../../wit/crowbar-extension@1",
    world: "extension",
    generate_all,
});

use crowbar::extension::types::{ActionResult, Context, Error, ToolOutcome};
use crowbar::extension::{interop, storage};
use exports::crowbar::extension::guest::{Guest, SlotItem};

const INTERFACE: &str = "crowbar:forge/hosting";
const PULL_REQUEST_FOR: &str = "pull-request-for";
const PULL_REQUEST_ACTION: &str = "consumer.pull-request";
const AVAILABLE_ACTION: &str = "consumer.available";
const CATALOGUE_ACTION: &str = "consumer.catalogue";
const LAST_EVENT_ACTION: &str = "consumer.last-event";
const LAST_EVENT_KEY: &str = "last-event";
const NO_PAYLOAD: &str = "null";

struct Component;

fn last_event() -> Result<String, Error> {
    let stored = storage::get(LAST_EVENT_KEY)?;
    let payload = stored.map(|entry| String::from_utf8_lossy(&entry.value).into_owned());
    Ok(payload.unwrap_or_else(|| NO_PAYLOAD.to_string()))
}

fn catalogue() -> String {
    let interfaces: Vec<String> = interop::catalogue()
        .iter()
        .map(|entry| format!("\"{}\"", entry.iface))
        .collect();
    format!("[{}]", interfaces.join(","))
}

fn record_event(id: &str, name: &str, payload: &str) -> Result<(), Error> {
    let record = format!("{{\"id\":\"{id}\",\"name\":\"{name}\",\"payload\":{payload}}}");
    storage::set(LAST_EVENT_KEY, record.as_bytes(), None)?;
    Ok(())
}

impl Guest for Component {
    fn activate(_ctx: Context) -> Result<(), String> {
        Ok(())
    }

    fn deactivate() {}

    fn migrate(_from_version: u32) -> Result<(), String> {
        Ok(())
    }

    fn on_event(id: String, name: String, payload: String, _ctx: Context) -> Result<(), Error> {
        record_event(&id, &name, &payload)
    }

    fn slot(_surface: String, ctxs: Vec<Context>) -> Vec<Vec<SlotItem>> {
        ctxs.iter().map(|_| Vec::new()).collect()
    }

    fn action(id: String, _ctx: Context, values: String) -> Result<ActionResult, Error> {
        let value = match id.as_str() {
            PULL_REQUEST_ACTION => interop::call(INTERFACE, PULL_REQUEST_FOR, &values)?,
            AVAILABLE_ACTION => interop::available(INTERFACE).to_string(),
            CATALOGUE_ACTION => catalogue(),
            LAST_EVENT_ACTION => last_event()?,
            _ => NO_PAYLOAD.to_string(),
        };
        Ok(ActionResult { value, then: None })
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
