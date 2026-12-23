use std::rc::Rc;

use gpui::{Context, Window};
use panehost::{ExtensionEvent, HostEvent};
use protocol::{EventName, ExtensionId, HostId, SpaceId};
use store::extensions::PageCall;

use crate::shell::shell_state::bridge::host::event::outcome::Outcome;
use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(crate) fn serve_host_outcome(
        &mut self,
        mut outcome: Outcome,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.show_pane_toasts(std::mem::take(&mut outcome.toasts), cx);
        self.serve_pane_modal(std::mem::take(&mut outcome.modal), window, cx);
        self.apply_outcome(outcome, cx);
    }

    pub(super) fn post_page_calls(
        &self,
        asked: Vec<HostEvent>,
    ) {
        for event in asked {
            self.post_page_call(event);
        }
    }

    fn post_page_call(
        &self,
        asked: HostEvent,
    ) {
        let HostEvent::PageRequested {
            pane,
            id,
            extension,
            method,
            params,
            thread,
            folder,
        } = asked
        else {
            return;
        };
        let shown = self.state.tab_space_of(&pane);
        let tab_space = match shown {
            "" => self.data.active_project().unwrap_or_default(),
            space => space.to_owned(),
        };
        let call = PageCall {
            extension: extension.as_str().to_owned(),
            action: method.as_str().to_owned(),
            values: Some(params).filter(|values| !values.is_null()),
            thread,
            folder,
            pane: pane.as_str().to_owned(),
            request: id,
        };
        self.data.run_page_action(&tab_space, call);
    }

    pub(crate) fn serve_extension_outcome(
        &mut self,
        outcome: store::Outcome,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match outcome {
            store::Outcome::PageAnswered {
                pane,
                request,
                result,
            } => {
                let answered = self.state.answer_page(&pane, request, result);
                self.serve_host_outcome(answered, window, cx);
            },
            store::Outcome::ExtensionsChanged(host) => self.show_extension_status(&host, cx),
            store::Outcome::Footer {
                pane,
                space,
                contributors,
            } => self.relay_footer((&pane, &space), &contributors),
            attached @ store::Outcome::Attach { .. } => self.attach_followed(attached),
            heard => self.deliver_heard(heard),
        }
    }

    fn deliver_heard(
        &self,
        outcome: store::Outcome,
    ) {
        let store::Outcome::ExtensionEvent {
            extension,
            space,
            name,
            payload,
            ..
        } = outcome
        else {
            return;
        };
        let named = (ExtensionId::new(extension), EventName::new(name));
        let (Ok(extension_id), Ok(name)) = named else {
            tracing::warn!("an extension event names no extension or event");
            return;
        };
        self.state.deliver_extension_event(ExtensionEvent {
            extension_id,
            space_id: SpaceId::new(space).ok(),
            name,
            payload,
        });
    }

    fn show_extension_status(
        &mut self,
        host: &HostId,
        cx: &mut Context<'_, Self>,
    ) {
        let data = Rc::clone(&self.data);
        let active = data.active_project();
        let reaches = |space: &str| {
            let space = Some(space).filter(|space| !space.is_empty());
            let held = space
                .or(active.as_deref())
                .and_then(|space| data.project_host(space));
            held.as_deref() == Some(host.as_str())
        };
        for status in self.data.page_statuses(host) {
            self.state.show_extension_status(&status, &reaches);
        }
        self.refresh(cx);
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use daemonapi::FakeDaemon;
    use gpui::TestAppContext;
    use protocol::{
        MethodName, PaneFrame, PaneId, PaneTypeId, RequestId, RpcOutcome, RpcResponse, ShellFrame,
    };
    use serde_json::{Value, json};
    use store::extensions::HostExtensionSet;
    use webview::Call;

    use super::*;
    use crate::shell::shell_view::test_support::{
        Opened, SPACE, open_shell_to, panes_of, review_command, run_extension, tell_shell,
    };
    use crate::system::test_support::{GIT_REVIEW, local};

    const ACTION: &str = "/v1/ext/git/action";
    const CHANGED: &str = "git.review-changed";

    struct Page {
        opened: Opened,
        pane: PaneId,
        daemon: Arc<FakeDaemon>,
        extensions: Arc<HostExtensionSet>,
    }

    fn page(cx: &mut TestAppContext) -> Page {
        let daemon = FakeDaemon::shared();
        daemon.ok("POST", ACTION, r#"{"value":"{\"n\":1}"}"#);
        daemon.ok(
            "GET",
            "/v1/extensions/contributions",
            r#"{"extensions":[]}"#,
        );
        daemon.ok("GET", "/v1/permissions", "[]");
        daemon.ok("GET", "/v1/settings", "[]");
        let (mut opened, extensions) = open_shell_to(cx, &daemon);
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.data.list_projects(&[SPACE]);
        });
        run_extension(&mut opened, &review_command());
        let shell = opened.shell.clone();
        let pane = shell.read_with(&opened.window, |shell, _| panes_of(shell, GIT_REVIEW));
        let pane = pane.into_iter().next().expect("a review tab");
        let register = PaneFrame::Register {
            type_id: PaneTypeId::new(GIT_REVIEW).unwrap(),
            sdk: protocol::SDK_VERSION,
        };
        tell_shell(&mut opened, (&pane, register));
        Page {
            opened,
            pane,
            daemon,
            extensions,
        }
    }

    fn drive(page: &mut Page) {
        let sent = page.opened.streams.spawn(async {});
        page.opened.streams.block_on(sent).unwrap();
        page.opened.window.run_until_parked();
    }

    fn frames(page: &Page) -> Vec<String> {
        let calls = page.opened.mock.calls().into_iter();
        let evals = calls.filter_map(|call| match call {
            Call::Eval { script, .. } => Some(script.replace("\\\"", "\"")),
            _ => None,
        });
        evals.collect()
    }

    fn told(
        page: &Page,
        frame: &ShellFrame,
    ) -> usize {
        let text = protocol::encode(frame).unwrap();
        frames(page)
            .iter()
            .filter(|sent| sent.contains(&text))
            .count()
    }

    #[gpui::test]
    fn a_request_from_a_git_page_posts_once_as_the_page_and_is_answered(cx: &mut TestAppContext) {
        let mut page = page(cx);
        let request = PaneFrame::Request {
            id: RequestId::new(3),
            method: MethodName::new("git.status").unwrap(),
            params: json!({"path": "a"}),
        };
        let pane = page.pane.clone();
        tell_shell(&mut page.opened, (&pane, request));
        drive(&mut page);
        let posted: Vec<Value> = page
            .daemon
            .seen()
            .into_iter()
            .filter(|seen| seen.method == "POST" && seen.path == ACTION)
            .filter_map(|seen| seen.body)
            .collect();
        assert_eq!(posted.len(), 1, "one post");
        assert_eq!(posted[0]["origin"], "page");
        assert_eq!(posted[0]["spaceId"], SPACE);
        assert_eq!(posted[0]["values"], json!({"path": "a"}));
        let answered = RpcResponse::new(RequestId::new(3), RpcOutcome::Ok(json!({"n": 1})));
        assert_eq!(told(&page, &ShellFrame::Response(answered)), 1);
    }

    fn heard(page: &mut Page) {
        let event = store::Outcome::ExtensionEvent {
            host: "local".into(),
            extension: "git".into(),
            space: SPACE.into(),
            name: CHANGED.into(),
            payload: json!({"n": 1}),
        };
        let shell = page.opened.shell.clone();
        shell.update_in(&mut page.opened.window, |shell, window, cx| {
            shell.on_data_outcome(event, window, cx);
        });
    }

    fn events(page: &Page) -> usize {
        let marker = format!(r#""name":"{CHANGED}""#);
        frames(page)
            .iter()
            .filter(|sent| sent.contains(&marker))
            .count()
    }

    #[gpui::test]
    fn an_event_reaches_only_a_page_that_subscribed_to_it(cx: &mut TestAppContext) {
        let mut page = page(cx);
        heard(&mut page);
        let before = events(&page);
        let subscribe = PaneFrame::Subscribe {
            id: RequestId::new(1),
            event: EventName::new(CHANGED).unwrap(),
        };
        let pane = page.pane.clone();
        tell_shell(&mut page.opened, (&pane, subscribe));
        heard(&mut page);
        assert_eq!((before, events(&page)), (0, 1));
    }

    fn record(
        page: &mut Page,
        host: &HostId,
        (desired, state): (&str, &str),
    ) {
        let records = format!(
            r#"{{"extensions":[{{"id":"git","desired":"{desired}","state":"{state}"}}],"safeMode":{{"active":false,"blamed":[]}}}}"#
        );
        page.daemon.ok("GET", "/v1/extensions", &records);
        let followed = page.extensions.on(host);
        page.opened.streams.block_on(followed.connect()).unwrap();
        page.opened.window.run_until_parked();
    }

    fn display(page: &Page) -> panehost::PaneDisplay {
        let shell = &page.opened.shell;
        shell.read_with(&page.opened.window, |shell, _| {
            shell.state.host().display(&page.pane)
        })
    }

    #[gpui::test]
    fn a_disabled_record_shows_in_its_page_until_a_running_one_recovers_it(
        cx: &mut TestAppContext
    ) {
        let mut page = page(cx);
        record(&mut page, &local(), ("disabled", "off"));
        let off = panehost::PaneDisplay::Error {
            message: "extension Disabled".into(),
        };
        assert_eq!(display(&page), off);
        record(&mut page, &local(), ("enabled", "running"));
        assert_eq!(display(&page), panehost::PaneDisplay::Web);
    }

    #[gpui::test]
    fn a_disabled_extension_of_a_remote_host_leaves_the_local_page_alone(cx: &mut TestAppContext) {
        let mut page = page(cx);
        page.opened
            .shell
            .update(&mut page.opened.window, |shell, _| {
                shell.data.pair_empty_host("h1");
            });
        let remote = HostId::new("h1").unwrap();
        record(&mut page, &remote, ("disabled", "off"));
        assert_eq!(display(&page), panehost::PaneDisplay::Web);
    }
}
