use std::sync::Arc;

use tauri::webview::{PageLoadEvent, PageLoadPayload};
use tauri::{Builder, Manager as _, Runtime, Webview};

use crate::host::registry::Hosts;
use crate::host::token::{Keyring, Store};
use crate::host::{command, token};
use crate::net::api_proxy;
use crate::net::ws_bridge::{self, Manager};

mod init_scripts;
mod logging;
mod navigation;
mod navigation_decision;

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    match assemble::<tauri::Wry>().build(tauri::generate_context!()) {
        Ok(app) => app.run(|_, _| {}),
        Err(error) => {
            log::error!("error building Tauri app: {error}");
            std::process::abort()
        },
    }
}

fn assemble<R: Runtime>() -> Builder<R> {
    base_builder()
        .manage(Manager::default())
        .manage(Arc::new(Keyring::default()) as Arc<dyn Store>)
        .manage(Hosts::default())
        .on_page_load(close_orphaned_connections)
        .invoke_handler(tauri::generate_handler![
            ws_bridge::ws_open,
            ws_bridge::ws_send,
            ws_bridge::ws_close,
            token::forget_host_token,
            api_proxy::pairing::greet_remote_host,
            api_proxy::pairing::pair_remote_host,
            api_proxy::probe::probe_remote_fingerprint,
            command::register_remote_host,
            command::unregister_remote_host,
        ])
}

fn base_builder<R: Runtime>() -> Builder<R> {
    let builder = Builder::new()
        .plugin(tauri_plugin_dialog::init())
        .plugin(logging::plugin())
        .plugin(init_scripts::bootstrap())
        .plugin(navigation::plugin())
        .plugin(tauri_plugin_crowbar_chrome::init())
        .register_asynchronous_uri_scheme_protocol("crowbar", |ctx, request, responder| {
            api_proxy::handle_request(&ctx, request, responder);
        });
    with_console_forward(builder)
}

#[cfg(debug_assertions)]
fn with_console_forward<R: Runtime>(builder: Builder<R>) -> Builder<R> {
    builder.plugin(init_scripts::console_forward())
}

#[cfg(not(debug_assertions))]
fn with_console_forward<R: Runtime>(builder: Builder<R>) -> Builder<R> {
    builder
}

fn close_orphaned_connections<R: Runtime>(
    webview: &Webview<R>,
    payload: &PageLoadPayload<'_>,
) {
    if payload.event() != PageLoadEvent::Started {
        return;
    }
    webview
        .app_handle()
        .state::<Manager>()
        .close_for_window(webview.label());
}

#[cfg(test)]
mod tests {
    use super::*;
    use tauri::test::{mock_context, noop_assets, MockRuntime};

    #[test]
    fn the_app_assembles_with_every_plugin_and_command_registered() {
        let built = assemble::<MockRuntime>().build(mock_context(noop_assets()));
        assert!(built.is_ok(), "assembly failed: {:?}", built.err());
    }
}
