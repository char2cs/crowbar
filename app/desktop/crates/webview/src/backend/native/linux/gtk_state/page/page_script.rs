use crate::backend::native::linux::gtk_state::GtkState;
use crate::error::Result;
use crate::hosted_page::view::Id;

impl GtkState {
    pub(crate) fn ask(
        &self,
        id: Id,
        script: &str,
        reply: Box<dyn Fn(String) + Send>,
    ) -> Result<()> {
        Ok(self
            .live(id)?
            .view
            .evaluate_script_with_callback(script, reply)?)
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;
    use std::sync::mpsc;
    use std::time::{Duration, Instant};

    use gtk::glib::Cast as _;
    use gtk::prelude::WidgetExt as _;
    use platform::{InputFocus, PageShape};
    use webkit2gtk::WebViewExt as _;
    use wry::WebViewExtUnix as _;

    use super::*;
    use crate::backend::host_config::HostConfig;
    use crate::error::Error;
    use crate::hosted_page::scheme::{ProtocolHandler, ProtocolRequest, ProtocolResponder};
    use crate::hosted_page::view::{Bounds, Config, Kind, ParentWindow, Visibility};

    const ANSWER_WAIT: Duration = Duration::from_secs(30);

    const SMALL: Bounds = Bounds {
        x: 0.0,
        y: 0.0,
        width: 10.0,
        height: 10.0,
    };

    struct Silent;

    impl ProtocolHandler for Silent {
        fn handle(
            &self,
            _request: ProtocolRequest,
            _responder: ProtocolResponder,
        ) {
        }
    }

    fn state() -> GtkState {
        let config = HostConfig {
            scheme: "crowbar".into(),
            protocol: Arc::new(Silent),
            data_dir: None,
        };
        let focus = (
            InputFocus::connect().unwrap(),
            PageShape::connect().unwrap(),
        );
        GtkState::new(config, focus)
    }

    fn config() -> Config {
        Config {
            url: "data:text/html,<p>x</p>".into(),
            bounds: SMALL,
            kind: Kind::Core,
            visibility: Visibility::Shown,
            background: None,
            initialization_script: None,
            on_ipc: Arc::new(|_| {}),
            on_page: None,
        }
    }

    fn parent_xid() -> (gtk::Window, u32) {
        let window = gtk::Window::new(gtk::WindowType::Toplevel);
        window.show_all();
        let xid = window
            .window()
            .and_then(|window| window.downcast::<gdkx11::X11Window>().ok())
            .and_then(|window| u32::try_from(window.xid()).ok())
            .unwrap();
        (window, xid)
    }

    fn finished_loading(state: &GtkState) -> bool {
        let view = state.live(Id(1)).unwrap().view.webview();
        !view.is_loading() && view.estimated_load_progress() >= 1.0
    }

    #[test]
    #[ignore = "needs display"]
    fn a_page_answers_the_script_asked_of_it_and_an_unknown_view_is_refused() {
        gtk::init().unwrap();
        let mut state = state();
        let (_window, parent) = parent_xid();
        state
            .create(Id(1), ParentWindow::X11(parent), &config())
            .unwrap();
        let loaded = Instant::now() + ANSWER_WAIT;
        while !finished_loading(&state) && Instant::now() < loaded {
            gtk::main_iteration_do(false);
        }
        let (sink, answers) = mpsc::channel();
        let reply = Box::new(move |text| sink.send(text).unwrap_or_default());
        state.ask(Id(1), "1+1", reply).unwrap();
        let deadline = Instant::now() + ANSWER_WAIT;
        let answer = std::iter::repeat_with(|| {
            gtk::main_iteration_do(true);
            answers.try_recv().ok()
        })
        .take_while(|_| Instant::now() < deadline)
        .flatten()
        .next();
        assert_eq!(answer.as_deref(), Some("2"));
        let refused = state.ask(Id(2), "1", Box::new(drop));
        assert!(
            matches!(refused, Err(Error::UnknownWebView(_))),
            "{refused:?}"
        );
    }
}
