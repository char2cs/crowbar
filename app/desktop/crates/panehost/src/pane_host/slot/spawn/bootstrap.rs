use protocol::HostId;

use crate::pane_host::slot::holder::token::Token;

const CHANNEL_SCRIPT: &str = include_str!("bootstrap.js");

pub(crate) fn bootstrap_script(
    scheme: &str,
    host: &HostId,
    token: &Token,
) -> String {
    let config = serde_json::json!({
        "api": format!("{scheme}://{host}"),
        "host": host.as_str(),
        "token": token.as_str(),
    });
    format!("window.__CROWBAR__ = {config};\n{CHANNEL_SCRIPT}")
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn config_names_the_api_base_and_host_and_the_channel_follows() {
        let host = HostId::new("local").unwrap();
        let token = Token::random().unwrap();
        let script = bootstrap_script("crowbar", &host, &token);
        let config = format!(
            r#"window.__CROWBAR__ = {{"api":"crowbar://local","host":"local","token":"{}"}};"#,
            token.as_str()
        );
        assert!(script.starts_with(&config), "config first");
        assert!(
            script.contains("__crowbarReceive"),
            "channel script is appended"
        );
        assert!(
            script.contains("token + '.' + generation + ':' + text"),
            "envelope"
        );
        assert!(
            script.contains("delete window.__CROWBAR__.token;"),
            "the token is not left on the window"
        );
        assert!(script.contains("/__crowbar/relay"), "relay lookup");
    }

    #[cfg(target_os = "linux")]
    use crate::test_support::display::bundle_frames::Frames;
    #[cfg(target_os = "linux")]
    use crate::test_support::display::framing;
    #[cfg(target_os = "linux")]
    use crate::test_support::display::stage::{Stage, TestResult};

    #[cfg(target_os = "linux")]
    const PAGE: &str = "<input id=composer><div id=menu tabindex=0></div><script>
composer.addEventListener('keydown', (event) => event.stopPropagation());
menu.addEventListener('keydown', (event) => event.preventDefault());
addEventListener('load', () => window.crowbar.post('ready'));
addEventListener('focus', () => window.crowbar.post('focused'));
addEventListener('blur', () => window.crowbar.post('blurred'));
</script>";
    #[cfg(target_os = "linux")]
    const BINDINGS: &str = "__crowbarReceive(JSON.stringify({ kind: 'keybindings', bindings: [
  { keys: 'mod+b', command: 'navigation.toggleSidebar' },
  { keys: 'mod+t', command: 'tabs.new' },
  { keys: 'mod+j', command: 'tabs.newTerminal' },
  { keys: 'mod+f', command: 'search.open' },
  { keys: 'escape', command: 'sidebar.dismissDrawer' },
  { keys: 'mod+e', command: 'test.unnamed' },
] }))";
    #[cfg(target_os = "linux")]
    const PRESSES: &str = "
const press = (target, key, ctrlKey = true) => target.dispatchEvent(
  new KeyboardEvent('keydown', { key, ctrlKey, bubbles: true, cancelable: true }));
press(composer, 'b');
press(document.body, 't');
press(menu, 'j');
press(menu, 'f');
press(document.body, 'Escape', false);
document.body.dispatchEvent(new KeyboardEvent('keydown',
  { key: 'e', ctrlKey: true, metaKey: true, bubbles: true, cancelable: true }));
window.crowbar.post('done');";
    #[cfg(target_os = "linux")]
    const PRESS: &str =
        "document.body.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }));
window.crowbar.post('pressed');";
    #[cfg(target_os = "linux")]
    fn assert_ran_only_what_the_page_left_alone(heard: &[String]) {
        let ran = |command: &str| heard.iter().any(|message| message.contains(command));
        assert!(
            !ran("navigation.toggleSidebar"),
            "the shell took the composer's key: {heard:?}"
        );
        assert!(ran("tabs.new"), "the shell missed a free chord: {heard:?}");
        assert!(
            !ran("tabs.newTerminal") && !ran("search.open"),
            "the shell ran over a prevented key: {heard:?}"
        );
        assert!(
            !ran("test.unnamed"),
            "a modifier the chord does not name was ignored: {heard:?}"
        );
        assert!(
            ran("sidebar.dismissDrawer"),
            "a key the page left alone did not run: {heard:?}"
        );
    }

    #[cfg(target_os = "linux")]
    fn a_page_that_handles_a_chord_keeps_it_from_the_shell(stage: &Stage) -> TestResult {
        let slot = stage.open("chords")?;
        stage.heard_until("chords", "ready");
        slot.handle.eval(BINDINGS)?;
        slot.handle.eval(PRESSES)?;
        let heard = stage.heard_until("chords", "done");
        assert_ran_only_what_the_page_left_alone(&heard);
        Ok(())
    }

    #[cfg(target_os = "linux")]
    fn only_a_press_on_the_page_reports_that_it_took_the_keyboard(stage: &Stage) -> TestResult {
        let slot = stage.open("press")?;
        stage.heard_until("press", "ready");
        let reported = |last: &str| {
            stage
                .heard_until("press", last)
                .iter()
                .any(|message| message.contains("shell.focus"))
        };
        slot.handle.focus()?;
        assert!(
            !reported("focused"),
            "the shell handing the page the keyboard"
        );
        slot.handle.focus_parent()?;
        assert!(!reported("blurred"), "the shell taking the keyboard back");
        slot.handle.eval(PRESS)?;
        assert!(reported("pressed"), "a press on the page");
        Ok(())
    }

    #[cfg(target_os = "linux")]
    fn framed_documents_reach_nothing(
        stage: &Stage,
        frames: &Frames,
    ) -> TestResult {
        framing::assert_reached_nothing(stage, "framing")?;
        framing::assert_reached_nothing(stage, "preview")?;
        let block = framing::assert_reached_nothing(stage, "block")?;
        assert!(Frames::echoed(&block), "the block text arrived: {block}");
        assert!(Frames::kept_to_its_folder(&block), "{block}");
        let embedding = framing::assert_reached_nothing(stage, "embedding")?;
        for seen in [
            "\"channel\":\"undefined undefined\"",
            "\"ipc\":\"undefined\"",
        ] {
            assert_eq!(embedding.matches(seen).count(), 2, "{seen}: {embedding}");
        }
        assert!(embedding.contains("told by the preview"), "{embedding}");
        assert!(frames.was_never_dialled(), "a frame opened a socket");
        Ok(())
    }

    #[cfg(target_os = "linux")]
    fn a_block_whose_text_streams_in_ends_with_the_newest(stage: &Stage) -> TestResult {
        let _slot = stage.open("streamed")?;
        let heard = stage.heard_until("streamed", "done");
        assert_eq!(heard, ["newest shown"]);
        Ok(())
    }

    #[cfg(target_os = "linux")]
    #[test]
    #[ignore = "needs display"]
    fn bootstrapped_pages_on_x11() -> TestResult {
        let mut frames = Frames::listening()?;
        let mut pages = std::mem::take(&mut frames.pages);
        pages.extend([("chords", PAGE.to_owned()), ("press", PAGE.to_owned())]);
        pages.extend(framing::pages());
        let stage = Stage::new(pages)?;
        a_page_that_handles_a_chord_keeps_it_from_the_shell(&stage)?;
        only_a_press_on_the_page_reports_that_it_took_the_keyboard(&stage)?;
        a_block_whose_text_streams_in_ends_with_the_newest(&stage)?;
        framed_documents_reach_nothing(&stage, &frames)
    }
}
