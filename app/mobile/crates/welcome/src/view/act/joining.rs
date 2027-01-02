use std::future::Future;
use std::sync::Arc;

use gpui::{AsyncApp, Context, WeakEntity};
use protocol::HostId;
use tokio::task::JoinHandle;
use transport::{Error, Transport};

use crate::event::Event;
use crate::journey::step::Step;
use crate::meeting::connected::Connected;
use crate::meeting::errand::Errand;
use crate::meeting::introduction::Introduction;
use crate::meeting::pairing::{Paired, Pairing};
use crate::meeting::trouble::Trouble;
use crate::view::View;

const LOST: f32 = 0.0;

type Told<T> = Result<T, Error>;
type Hear<T> = fn(&mut View, Told<T>, &mut Context<'_, View>);

impl View {
    pub(in crate::view) fn try_again(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        match self.journey.step() {
            Step::Address => self.ask_at_address(cx),
            _ => self.join(cx),
        }
    }

    pub(in crate::view) fn join(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(computer) = &self.meeting.computer else {
            return;
        };
        let awaited = self.parts.start.awaited().cloned();
        match computer.introduction.clone() {
            Introduction::Scanned(link) => {
                let work = self.pairing(awaited).by_link(*link);
                self.send(work, Self::hear_joined, cx);
            },
            Introduction::Sent(link) => {
                let work = self.pairing(None).by_link(*link);
                self.send(work, Self::hear_joined, cx);
            },
            Introduction::Address {
                endpoint,
                fingerprint,
            } => {
                let code = self.handed_in.clone();
                let work = self.pairing(awaited).by_code((endpoint, fingerprint), code);
                self.send(work, Self::hear_joined, cx);
            },
        }
    }

    fn pairing(
        &self,
        awaited: Option<HostId>,
    ) -> Pairing {
        Pairing {
            transport: Arc::<Transport>::clone(&self.parts.transport),
            device: self.parts.device.clone(),
            awaited,
        }
    }

    pub(in crate::view) fn send<T: Send + 'static>(
        &mut self,
        work: impl Future<Output = Result<T, Error>> + Send + 'static,
        hear: Hear<T>,
        cx: &mut Context<'_, Self>,
    ) {
        let work = self.parts.runtime.spawn(work);
        let abort = work.abort_handle();
        let answer = cx.spawn(async move |view, cx| listen(view, work, hear, cx).await);
        self.meeting.begin(Errand {
            work: abort,
            _answer: answer,
        });
        cx.notify();
    }

    fn hear_joined(
        &mut self,
        told: Result<Paired, Error>,
        cx: &mut Context<'_, Self>,
    ) {
        match told {
            Ok((host, joined)) => {
                let name = self.name_of(&host);
                self.connect(Connected { host, name }, joined.accept(), cx);
            },
            Err(error) => self.stumble(&error, cx),
        }
    }

    fn name_of(
        &self,
        host: &HostId,
    ) -> String {
        let known = self.parts.transport.registry().known(host);
        let kept = known.and_then(|known| known.name().map(str::to_owned));
        kept.unwrap_or_else(|| self.meeting.name())
    }

    fn connect(
        &mut self,
        connected: Connected,
        client: String,
        cx: &mut Context<'_, Self>,
    ) {
        let host = connected.host.clone();
        self.connected = Some(connected);
        cx.emit(Event::Paired { host, client });
        self.go_to(Step::Spaces, cx);
    }

    fn stumble(
        &mut self,
        error: &Error,
        cx: &mut Context<'_, Self>,
    ) {
        tracing::warn!(%error, "connecting to a computer failed");
        let trouble = self.meeting.trouble_from(error);
        self.meeting.fail(trouble);
        match (self.journey.step(), trouble) {
            (Step::Scan, Trouble::LinkSpent) => self.look_again(cx),
            (Step::Code, Trouble::CodeRefused) => self.clear_code(cx),
            (Step::Code, Trouble::AnotherComputer) => self.doubt_address(cx),
            _ => {},
        }
    }

    fn look_again(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let (now, motion) = Self::clock(cx);
        self.journey.lock.go(LOST, now, motion);
        self.meeting.computer = None;
    }

    pub(in crate::view) fn doubt_address(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.go_to(Step::Address, cx);
        self.forget_what_was_ahead(cx);
        self.clear_code(cx);
        self.meeting.fail(Trouble::AnotherComputer);
    }
}

async fn listen<T>(
    view: WeakEntity<View>,
    work: JoinHandle<Told<T>>,
    hear: Hear<T>,
    cx: &mut AsyncApp,
) {
    let Ok(told) = work.await else {
        return;
    };
    let heard = view.update(cx, |view, cx| {
        view.meeting.errand = None;
        hear(view, told, cx);
        cx.notify();
    });
    if let Err(gone) = heard {
        tracing::debug!(%gone, "the pages closed before the computer answered");
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sheet::{Answer, Request};
    use transport::PairingLink;

    use super::*;
    use crate::meeting::computer::Computer;
    use crate::view::test_support::opened::{LINK, Opened};

    const NETWORK: &str =
        "Crowbar may not use the local network. Allow it in iOS Settings, then try again.";

    fn network_closed() -> Error {
        Error::LocalNetworkClosed {
            endpoint: "studio-mac.local:3737".to_owned(),
            source: std::io::ErrorKind::HostUnreachable.into(),
        }
    }

    fn stumble(
        opened: &mut Opened<'_>,
        error: &Error,
    ) {
        let introduction = Introduction::Address {
            endpoint: "studio-mac.local:3737".into(),
            fingerprint: String::new(),
        };
        stumble_over(opened, introduction, error);
    }

    fn stumble_over(
        opened: &mut Opened<'_>,
        introduction: Introduction,
        error: &Error,
    ) {
        opened.change(|view, cx| {
            view.meeting.computer = Some(Computer::known_by(introduction));
            view.stumble(error, cx);
        });
    }

    #[gpui::test]
    fn without_the_local_network_it_says_why_and_offers_another_try(cx: &mut TestAppContext) {
        let mut opened = Opened::first(cx);
        opened.stand_at(Step::Scan);
        stumble(&mut opened, &network_closed());
        let title = opened.label_of("title");
        assert_eq!(title, "Can\u{2019}t reach studio-mac.local");
        assert_eq!(opened.label_of("note"), NETWORK);
        assert_eq!(opened.label_of("again"), "Try again");
        assert!(opened.shows("type"));
        opened.stand_at(Step::Address);
        stumble(&mut opened, &network_closed());
        assert_eq!(opened.label_of("note"), format!("{title}. {NETWORK}"));
        assert_eq!(opened.label_of("continue"), "Try again");
    }

    #[gpui::test]
    fn the_local_network_is_tried_again_when_the_app_comes_back(cx: &mut TestAppContext) {
        let mut opened = Opened::first(cx);
        for step in [Step::Scan, Step::Address] {
            opened.stand_at(step);
            stumble(&mut opened, &Error::HostUnreachable("asleep".to_owned()));
            opened.answer(&Answer::Return);
            let is_silent = !opened.shows("settings") && !opened.is_connecting();
            assert!(
                is_silent,
                "{step:?}: no setting helps a computer that sleeps"
            );
            opened.write("studio-mac.local");
            stumble(&mut opened, &network_closed());
            opened.press("settings");
            assert_eq!(opened.requests().last(), Some(&Request::OpenIosSettings));
            assert!(!opened.is_connecting());
            opened.answer(&Answer::Return);
            assert!(opened.is_connecting(), "{step:?}");
            opened.change(|view, _| view.meeting.part());
        }
    }

    #[gpui::test]
    fn a_computer_that_changed_since_it_was_compared_is_not_trusted(cx: &mut TestAppContext) {
        let mut opened = Opened::first(cx);
        opened.stand_at(Step::Address);
        opened.change(|view, cx| view.go_to(Step::Code, cx));
        let changed = Error::IdentityChanged("studio-mac.local:3737".into());
        stumble(&mut opened, &changed);
        assert!(opened.shows("address"));
        assert_eq!(
            opened.label_of("note"),
            "Then this address leads to another computer. Check it."
        );
    }

    const SPENT: &str = "That code can\u{2019}t be used any more";
    const WHY: &str = "It was used already, or its time ran out. For a new one, open Settings on the computer, then Devices, and press Add a device. No screen there? Run crowbar pair.";

    fn explains(
        opened: &mut Opened<'_>,
        answer: &Answer,
    ) {
        opened.answer(answer);
        opened.settle();
        assert_eq!(opened.label_of("title"), SPENT, "{answer:?}");
        assert_eq!(opened.label_of("note"), WHY, "{answer:?}");
        assert!(opened.shows("type"), "the way by typing is open");
    }

    #[gpui::test]
    fn a_spent_link_is_explained_with_the_camera_and_without_it(cx: &mut TestAppContext) {
        let link = Box::new(PairingLink::parse(LINK).unwrap());
        let scanned = Introduction::Scanned(link.clone());
        for introduction in [Introduction::Sent(link), scanned] {
            let mut opened = Opened::first(cx);
            opened.stand_at(Step::Scan);
            stumble_over(&mut opened, introduction, &Error::CodeRefused);
            explains(&mut opened, &Answer::Return);
            assert_eq!(opened.label_of("camera"), "Camera");
            explains(&mut opened, &Answer::CameraRefused);
            assert_eq!(opened.label_of("camera"), "The camera is off");
            assert_eq!(opened.label_of("settings"), "Open Settings");
        }
    }
}
